package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestQuestionSetExampleSavesAndReadsWithoutLosingFields(t *testing.T) {
	a := newTestApp(t)
	raw, err := os.ReadFile("../docs/contracts/examples/question.v2.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := saveQuestionSet(context.Background(), a.db, raw, t.TempDir()); err != nil {
		t.Fatalf("contract example was rejected: %v", err)
	}
	got, err := readQuestionSet(context.Background(), a.db, "mybank-t01-q032-034")
	if err != nil {
		t.Fatal(err)
	}
	gotJSON, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	var wantValue, gotValue any
	if err := json.Unmarshal(raw, &wantValue); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(gotJSON, &gotValue); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotValue, wantValue) {
		t.Fatalf("question set changed on save/read\nwant: %s\n got: %s", raw, gotJSON)
	}
}

func TestQuestionSetReadPreservesQuestionArrayOrder(t *testing.T) {
	a := newTestApp(t)
	raw, err := os.ReadFile("../docs/contracts/examples/question.v2.json")
	if err != nil {
		t.Fatal(err)
	}
	var set questionSet
	if err := json.Unmarshal(raw, &set); err != nil {
		t.Fatal(err)
	}
	set.ID = "reordered-set"
	set.Stimuli = nil
	set.Questions = []question{set.Questions[2], set.Questions[0], set.Questions[1]}
	data, err := json.Marshal(set)
	if err != nil {
		t.Fatal(err)
	}
	if err := saveQuestionSet(context.Background(), a.db, data, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	got, err := readQuestionSet(context.Background(), a.db, set.ID)
	if err != nil {
		t.Fatal(err)
	}
	gotData, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if got.Questions[0].Number != 34 || got.Questions[1].Number != 32 || got.Questions[2].Number != 33 {
		t.Fatalf("question order changed: %d, %d, %d", got.Questions[0].Number, got.Questions[1].Number, got.Questions[2].Number)
	}
	var wantValue, gotValue any
	if err := json.Unmarshal(data, &wantValue); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(gotData, &gotValue); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotValue, wantValue) {
		t.Fatalf("question order round-trip changed the record\nwant: %s\n got: %s", data, gotData)
	}
}

func TestQuestionSetRejectsContractRuleViolations(t *testing.T) {
	raw, err := os.ReadFile("../docs/contracts/examples/question.v2.json")
	if err != nil {
		t.Fatal(err)
	}
	var sample questionSet
	if err := json.Unmarshal(raw, &sample); err != nil {
		t.Fatal(err)
	}
	checks := []struct {
		name string
		edit func(*questionSet)
		want string
	}{
		{"wrong set size", func(s *questionSet) { s.Questions = s.Questions[:2] }, "needs 3 questions"},
		{"number outside part", func(s *questionSet) { s.Questions[0].Number = 31 }, "outside part 3 range"},
		{"option ids out of order", func(s *questionSet) { s.Questions[0].Options[1].ID = "C" }, "option 2 must be B"},
		{"answer is outside the allowed ids", func(s *questionSet) { s.Questions[0].Answer[0] = "E" }, "question set contract"},
		{"evidence references another set", func(s *questionSet) {
			var stimuli []questionStimulus
			if err := json.Unmarshal(s.Stimuli, &stimuli); err != nil {
				t.Fatal(err)
			}
			(*stimuli[0].Transcript)[1].EvidenceFor = ptr([]int{35})
			s.Stimuli, err = json.Marshal(stimuli)
			if err != nil {
				t.Fatal(err)
			}
		}, "evidenceFor question 35 is outside this set"},
	}
	for _, check := range checks {
		t.Run(check.name, func(t *testing.T) {
			set := sample
			set.Questions = append([]question(nil), sample.Questions...)
			for i := range set.Questions {
				set.Questions[i].Options = append([]questionOption(nil), sample.Questions[i].Options...)
				set.Questions[i].Answer = append([]string(nil), sample.Questions[i].Answer...)
			}
			check.edit(&set)
			data, err := json.Marshal(set)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := validateQuestionSet(data, t.TempDir()); err == nil || !strings.Contains(err.Error(), check.want) {
				t.Fatalf("got error %v, want it to contain %q", err, check.want)
			}
		})
	}
}

func TestQuestionSetRejectsPromptWhenPartOmitsIt(t *testing.T) {
	show := true
	set := questionSet{
		SchemaVersion: 2,
		ID:            "part-one",
		Exam:          "toeic-lr",
		Part:          1,
		Source:        questionSetSource{Collection: "test"},
		OptionsHidden: &show,
		Questions: []question{{
			Number: 1, Type: "single-choice", Prompt: &questionPrompt{Text: "not printed"},
			Options: []questionOption{{ID: "A", Text: "one"}, {ID: "B", Text: "two"}, {ID: "C", Text: "three"}, {ID: "D", Text: "four"}},
			Answer:  []string{"A"},
		}},
	}
	data, err := json.Marshal(set)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := validateQuestionSet(data, t.TempDir()); err == nil || !strings.Contains(err.Error(), "must omit prompt") {
		t.Fatalf("got error %v, want part 1 prompt rejection", err)
	}
}

func TestQuestionSetReplaceIsAtomicAndNumbersAreUniquePerTest(t *testing.T) {
	a := newTestApp(t)
	raw, err := os.ReadFile("../docs/contracts/examples/question.v2.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := saveQuestionSet(context.Background(), a.db, raw, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	var duplicate questionSet
	if err := json.Unmarshal(raw, &duplicate); err != nil {
		t.Fatal(err)
	}
	duplicate.ID = "duplicate-set"
	duplicate.Tags = ptr([]string{"replacement"})
	duplicateRaw, err := json.Marshal(duplicate)
	if err != nil {
		t.Fatal(err)
	}
	if err := saveQuestionSet(context.Background(), a.db, duplicateRaw, t.TempDir()); err == nil {
		t.Fatal("duplicate collection/test/question number was accepted")
	}
	if _, err := readQuestionSet(context.Background(), a.db, duplicate.ID); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("failed replacement left a partial set: %v", err)
	}
	var updated questionSet
	if err := json.Unmarshal(raw, &updated); err != nil {
		t.Fatal(err)
	}
	updated.Questions[0].Explanation = ptr("Corrected explanation.")
	updatedRaw, err := json.Marshal(updated)
	if err != nil {
		t.Fatal(err)
	}
	if err := saveQuestionSet(context.Background(), a.db, updatedRaw, t.TempDir()); err != nil {
		t.Fatalf("re-saving the same id failed: %v", err)
	}
	got, err := readQuestionSet(context.Background(), a.db, "mybank-t01-q032-034")
	if err != nil || len(got.Questions) != 3 || got.Questions[0].Explanation == nil || *got.Questions[0].Explanation != "Corrected explanation." {
		t.Fatalf("re-saving failed to replace content cleanly: count=%d error=%v", len(got.Questions), err)
	}

	if _, err := a.db.Exec(context.Background(), `
		INSERT INTO questions (set_id, collection, test_key, position, number, type, options, answer)
		VALUES ('mybank-t01-q032-034', 'mybank', 1, 3, 40, 'single-choice', '[{"id":"A"}]', 'B')`); err == nil {
		t.Fatal("database accepted an answer not present in options")
	}
	if _, err := a.db.Exec(context.Background(), `
		INSERT INTO questions (set_id, collection, test_key, position, number, type, options, answer)
		VALUES ('mybank-t01-q032-034', 'another-collection', 1, 3, 40, 'single-choice', '[{"id":"A"}]', 'A')`); err == nil {
		t.Fatal("database accepted question metadata that differs from its set")
	}
	if _, err := a.db.Exec(context.Background(), `
		INSERT INTO question_sets (id, exam, part, collection, options_hidden)
		VALUES ('visible-part-one', 'toeic-lr', 1, 'test', false)`); err == nil {
		t.Fatal("database accepted visible options for Part 1")
	}

	noTest := questionSet{
		SchemaVersion: 2,
		ID:            "no-test-a",
		Exam:          "toeic-lr",
		Part:          5,
		Source:        questionSetSource{Collection: "without-test"},
		Questions: []question{{
			Number: 101, Type: "single-choice",
			Options: []questionOption{{ID: "A", Text: "a"}, {ID: "B", Text: "b"}, {ID: "C", Text: "c"}, {ID: "D", Text: "d"}},
			Answer:  []string{"A"},
		}},
	}
	noTestRaw, err := json.Marshal(noTest)
	if err != nil {
		t.Fatal(err)
	}
	if err := saveQuestionSet(context.Background(), a.db, noTestRaw, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	noTest.ID = "no-test-b"
	noTestRaw, err = json.Marshal(noTest)
	if err != nil {
		t.Fatal(err)
	}
	if err := saveQuestionSet(context.Background(), a.db, noTestRaw, t.TempDir()); err == nil {
		t.Fatal("database accepted duplicate question numbers without a test id")
	}
}

func TestQuestionExamplePlaceholderIsNarrow(t *testing.T) {
	a := newTestApp(t)
	raw, err := os.ReadFile("../docs/contracts/examples/question.v2.json")
	if err != nil {
		t.Fatal(err)
	}
	wrongType := []byte(strings.Replace(string(raw), `"mediaType": "audio/mpeg"`, `"mediaType": "audio/wav"`, 1))
	if err := saveQuestionSet(context.Background(), a.db, wrongType, t.TempDir()); err == nil || !strings.Contains(err.Error(), "media/t01-032.mp3") {
		t.Fatalf("placeholder exception accepted the wrong media type: %v", err)
	}
	wrongID := []byte(strings.Replace(string(raw), "mybank-t01-q032-034", "other-question-set", 1))
	if err := saveQuestionSet(context.Background(), a.db, wrongID, t.TempDir()); err == nil || !strings.Contains(err.Error(), "media/t01-032.mp3") {
		t.Fatalf("placeholder exception accepted another set id: %v", err)
	}
}

func ptr[T any](value T) *T { return &value }

func TestQuestionAudioStimulusRejectsImageMedia(t *testing.T) {
	a := newTestApp(t)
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
	raw, err := os.ReadFile("../docs/contracts/examples/question.v2.json")
	if err != nil {
		t.Fatal(err)
	}
	raw = []byte(strings.Replace(string(raw), `"media/t01-032.mp3"`, `"media/pixel.dat"`, 1))
	raw = []byte(strings.Replace(string(raw), `"audio/mpeg"`, `"image/png"`, 1))
	raw = []byte(strings.Replace(string(raw), strings.Repeat("0", 64), hex.EncodeToString(digest[:]), 1))
	if err := saveQuestionSet(context.Background(), a.db, raw, mediaRoot); err == nil || !strings.Contains(err.Error(), "audio") {
		t.Fatalf("image media was accepted as an audio stimulus: %v", err)
	}
}
