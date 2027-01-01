package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/open-spaced-repetition/go-fsrs/v4"
)

func TestSharedEntriesAreVisibleAndProgressIsPerLearner(t *testing.T) {
	a := newTestApp(t)
	srv := httptest.NewServer(a.routes())
	defer srv.Close()
	An, binh := newClient(t, srv), newClient(t, srv)
	An.want(204, An.send("POST", "/api/register", `{"email":"an@example.com","password":"correct horse"}`, nil))
	binh.want(204, binh.send("POST", "/api/register", `{"email":"binh@example.com","password":"correct horse"}`, nil))

	shared := []byte(`{"schemaVersion":1,"id":"shared-1","term":"shared","pos":["v"],"ipa":"test-ipa","translation":"dùng chung","definition":"shared meaning","examples":[{"text":"shared example","translation":"ví dụ"}],"image":null,"source":{"collection":"test","topic":"topic","license":"CC0-1.0"},"tags":[]}`)
	if err := saveSharedEntry(context.Background(), a.db, shared, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	sharedAgain := []byte(`{"schemaVersion":1,"id":"shared-2","term":"shared again","translation":"dùng chung nữa","source":{"collection":"test","license":"CC0-1.0"}}`)
	updatedShared := []byte(`{"schemaVersion":1,"id":"shared-1","term":"shared updated","translation":"dùng chung mới","source":{"collection":"test","license":"CC0-1.0"}}`)
	if err := saveSharedEntry(context.Background(), a.db, sharedAgain, t.TempDir()); err != nil {
		t.Fatal(err)
	}

	var items []entryView
	An.want(200, An.do("GET", "/api/entries", "", nil, &items))
	if len(items) != 2 || !items[0].Shared || !items[1].Shared {
		t.Fatalf("shared entries not listed for An: %+v", items)
	}
	var saved entry
	for _, item := range items {
		if item.Entry.ID == "shared-1" {
			saved = item.Entry
		}
	}
	if saved.Term != "shared" || len(saved.POS) != 1 || saved.POS[0] != "v" || saved.IPA == nil || *saved.IPA != "test-ipa" || saved.Definition == nil || *saved.Definition != "shared meaning" || len(saved.Examples) != 1 || saved.Examples[0].Translation != "ví dụ" || string(saved.Image) != "null" || saved.Source.Topic == nil || *saved.Source.Topic != "topic" {
		t.Fatalf("shared contract fields were not read back: %+v", saved)
	}
	var q reviewQueue
	An.want(200, An.do("GET", "/api/review", "", nil, &q))
	if q.Entry == nil || q.Entry.ID != "shared-1" || q.Counts.New != 2 {
		t.Fatalf("An did not receive the shared review card: %+v", q)
	}
	An.want(200, An.send("POST", "/api/review/shared-1", `{"rating":4}`, &q))
	if q.Entry == nil || q.Entry.ID != "shared-2" {
		t.Fatalf("An's first shared card did not advance: %+v", q)
	}
	if err := saveSharedEntry(context.Background(), a.db, updatedShared, t.TempDir()); err != nil {
		t.Fatal(err)
	}

	An.want(404, An.send("DELETE", "/api/entries/shared-1", "", nil))
	var private entry
	binh.want(201, binh.send("POST", "/api/entries", `{"term":"private","translation":"riêng"}`, &private))
	sharedWithPrivateID := []byte(`{"schemaVersion":1,"id":"` + private.ID + `","term":"overwrite","translation":"ghi đè","source":{"collection":"test","license":"CC0-1.0"}}`)
	if err := saveSharedEntry(context.Background(), a.db, sharedWithPrivateID, t.TempDir()); err == nil {
		t.Fatal("shared save overwrote a private entry with the same id")
	}
	binh.want(404, binh.send("DELETE", "/api/entries/shared-1", "", nil))

	var binhItems []entryView
	binh.want(200, binh.do("GET", "/api/entries", "", nil, &binhItems))
	privateFound, sharedFound := false, 0
	for _, item := range binhItems {
		if item.Shared {
			sharedFound++
		} else if item.Entry.ID == private.ID {
			privateFound = true
		}
	}
	if len(binhItems) != 3 || sharedFound != 2 || !privateFound {
		t.Fatalf("private/shared entries not distinguished for Binh: %+v", binhItems)
	}
	updatedSeen := false
	for _, item := range binhItems {
		updatedSeen = updatedSeen || (item.Entry.ID == "shared-1" && item.Entry.Translation == "dùng chung mới")
	}
	if !updatedSeen {
		t.Fatalf("shared update did not reach other learners: %+v", binhItems)
	}
	binh.want(200, binh.do("GET", "/api/review", "", nil, &q))
	if q.Entry == nil || q.Entry.ID != "shared-1" || q.Counts.New != 3 {
		t.Fatalf("Binh's progress was changed by An's review: %+v", q)
	}

	userID := a.userIDFromEmail(t, "binh@example.com")
	if _, err := a.db.Exec(context.Background(), `
		INSERT INTO entries (id, owner_id, term, translation, collection)
		SELECT 'private-' || n, $1, 'private ' || n, 'riêng', 'personal'
		FROM generate_series(2, 19) n`, userID); err != nil {
		t.Fatal(err)
	}
	binh.want(200, binh.do("GET", "/api/review", "", nil, &q))
	if q.Counts.New != 20 {
		t.Fatalf("daily new limit did not count shared and private entries: %+v", q.Counts)
	}
}

func TestSharedEntryValidationAndUpsertPreserveProgress(t *testing.T) {
	a := newTestApp(t)
	ctx := context.Background()
	broken := []byte(`{"schemaVersion":1,"id":"bad","term":"","translation":"bản dịch","source":{"collection":"test"}}`)
	if err := saveSharedEntry(ctx, a.db, broken, t.TempDir()); err == nil || !strings.Contains(err.Error(), "entry contract") {
		t.Fatalf("broken contract record was not rejected with a reason: %v", err)
	}

	example, err := os.ReadFile("../docs/contracts/examples/vocabulary.v1.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := validateEntryJSON(example); err != nil {
		t.Fatalf("contract example did not validate against its schema: %v", err)
	}
	if err := saveSharedEntry(ctx, a.db, example, t.TempDir()); err == nil || !strings.Contains(err.Error(), "license") {
		t.Fatalf("entry with unknown license was not rejected: %v", err)
	}

	if err := saveSharedEntry(ctx, a.db, []byte(`{"schemaVersion":1,"id":"shared","term":"term","translation":"nghĩa","source":{"collection":"test","license":"CC0-1.0"}}`), t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if err := saveSharedEntry(ctx, a.db, []byte(`{"schemaVersion":1,"id":"restricted","term":"term","translation":"nghĩa","source":{"collection":"test","license":"CC-BY-NC-4.0"}}`), t.TempDir()); err == nil || !strings.Contains(err.Error(), "license") {
		t.Fatalf("restrictive license was accepted for shared content: %v", err)
	}
	var userID int64
	if err := a.db.QueryRow(ctx, `INSERT INTO users (email, password_hash) VALUES ('learner@example.com', '') RETURNING id`).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err := a.answer(ctx, userID, "shared", fsrs.Easy, time.Now()); err != nil {
		t.Fatal(err)
	}
	var beforeState int16
	var beforeDue time.Time
	var beforeReps int64
	if err := a.db.QueryRow(ctx, `SELECT state, due, reps FROM progress WHERE user_id = $1 AND entry_id = 'shared'`, userID).Scan(&beforeState, &beforeDue, &beforeReps); err != nil {
		t.Fatal(err)
	}
	var beforeLogs int
	if err := a.db.QueryRow(ctx, `SELECT count(*) FROM review_logs WHERE user_id = $1 AND entry_id = 'shared'`, userID).Scan(&beforeLogs); err != nil {
		t.Fatal(err)
	}
	if err := saveSharedEntry(ctx, a.db, []byte(`{"schemaVersion":1,"id":"shared","term":"updated","translation":"nghĩa mới","source":{"collection":"test","license":"CC0-1.0"}}`), t.TempDir()); err != nil {
		t.Fatal(err)
	}
	var term string
	if err := a.db.QueryRow(ctx, `SELECT term FROM entries WHERE id = 'shared'`).Scan(&term); err != nil || term != "updated" {
		t.Fatalf("shared content did not update: %q (%v)", term, err)
	}
	var afterState int16
	var afterDue time.Time
	var afterReps int64
	if err := a.db.QueryRow(ctx, `SELECT state, due, reps FROM progress WHERE user_id = $1 AND entry_id = 'shared'`, userID).Scan(&afterState, &afterDue, &afterReps); err != nil || afterState != beforeState || !afterDue.Equal(beforeDue) || afterReps != beforeReps {
		t.Fatalf("shared update changed progress: state=%d due=%s reps=%d (%v)", afterState, afterDue, afterReps, err)
	}
	var afterLogs int
	if err := a.db.QueryRow(ctx, `SELECT count(*) FROM review_logs WHERE user_id = $1 AND entry_id = 'shared'`, userID).Scan(&afterLogs); err != nil || afterLogs != beforeLogs {
		t.Fatalf("shared update changed review history: %d logs, want %d (%v)", afterLogs, beforeLogs, err)
	}
}

func TestSharedEntryMediaUsesFileContentAndHash(t *testing.T) {
	mediaRoot := t.TempDir()
	path := filepath.Join(mediaRoot, "media", "pixel.dat")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	image := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00\x1f\x15\xc4\x89")
	if err := os.WriteFile(path, image, 0o600); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(image)
	record, err := json.Marshal(map[string]any{
		"schemaVersion": 1, "id": "media", "term": "image", "translation": "ảnh",
		"image":  map[string]string{"path": "media/pixel.dat", "mediaType": "image/png", "sha256": hex.EncodeToString(digest[:])},
		"source": map[string]string{"collection": "test", "license": "CC0-1.0"},
	})
	if err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t)
	if err := saveSharedEntry(context.Background(), a.db, record, mediaRoot); err != nil {
		t.Fatalf("matching local media was rejected: %v", err)
	}
	audioRecord, err := json.Marshal(map[string]any{
		"schemaVersion": 1, "id": "audio-media", "term": "audio", "translation": "âm thanh",
		"audio":  map[string]string{"path": "media/pixel.dat", "mediaType": "image/png", "sha256": hex.EncodeToString(digest[:])},
		"source": map[string]string{"collection": "test", "license": "CC0-1.0"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := saveSharedEntry(context.Background(), a.db, audioRecord, mediaRoot); err == nil || !strings.Contains(err.Error(), "audio") {
		t.Fatalf("image media was accepted as entry audio: %v", err)
	}
	if err := saveSharedEntry(context.Background(), a.db, []byte(strings.Replace(string(record), hex.EncodeToString(digest[:]), strings.Repeat("0", 64), 1)), mediaRoot); err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatalf("bad media hash was not rejected: %v", err)
	}
}

func (a *app) userIDFromEmail(t *testing.T, email string) int64 {
	t.Helper()
	var id int64
	if err := a.db.QueryRow(context.Background(), `SELECT id FROM users WHERE email = $1`, email).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}
