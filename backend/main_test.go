package main

import (
	"cmp"
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	migratepgx "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/open-spaced-repetition/go-fsrs/v4"
	"golang.org/x/crypto/bcrypt"
)

func newTestDatabase(t *testing.T) string {
	t.Helper()
	ctx := context.Background()
	url := cmp.Or(os.Getenv("TEST_DATABASE_URL"), "postgres://sprout:sprout@localhost:5433/")
	admin, err := pgx.Connect(ctx, url+"postgres")
	if err != nil {
		t.Fatal("needs Postgres, run `docker compose up -d --wait`: ", err)
	}
	name := "test_" + strings.ToLower(t.Name())
	for _, q := range []string{"DROP DATABASE IF EXISTS " + name + " WITH (FORCE)", "CREATE DATABASE " + name} {
		if _, err := admin.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		admin.Exec(ctx, "DROP DATABASE "+name+" WITH (FORCE)")
		admin.Close(ctx)
	})
	return url + name
}

// newTestApp migrates a throwaway database, so it needs `docker compose up -d`.
func newTestApp(t *testing.T) *app {
	t.Helper()
	a, err := newApp(context.Background(), newTestDatabase(t), "http://frontend.test", time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// client is one browser: a cookie jar talking to the server through the frontend's origin.
type client struct {
	t    *testing.T
	http *http.Client
	url  string
}

func newClient(t *testing.T, srv *httptest.Server) *client {
	jar, _ := cookiejar.New(nil)
	return &client{t, &http.Client{Jar: jar}, srv.URL}
}

func (c *client) do(method, path, body string, headers map[string]string, out any) int {
	c.t.Helper()
	req, _ := http.NewRequest(method, c.url+path, strings.NewReader(body))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	if out != nil {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			c.t.Fatal(err)
		}
	}
	return res.StatusCode
}

func (c *client) send(method, path, body string, out any) int {
	c.t.Helper()
	var csrf struct{ Token string }
	c.do("GET", "/api/csrf", "", nil, &csrf)
	return c.do(method, path, body, map[string]string{"X-CSRF-Token": csrf.Token, "Origin": "http://frontend.test"}, out)
}

func (c *client) want(want, got int) {
	c.t.Helper()
	if got != want {
		c.t.Fatalf("status %d, want %d", got, want)
	}
}

func TestAPI(t *testing.T) {
	srv := httptest.NewServer(newTestApp(t).routes())
	defer srv.Close()
	an, binh := newClient(t, srv), newClient(t, srv)

	const login = `{"email":" An@Example.com ","password":"correct horse"}`
	an.want(401, an.do("GET", "/api/entries", "", nil, nil))

	// CSRF needs both the right origin and a valid token.
	an.want(403, an.do("POST", "/api/register", login, map[string]string{"Origin": "http://frontend.test"}, nil))
	var csrf struct{ Token string }
	an.do("GET", "/api/csrf", "", nil, &csrf)
	an.want(403, an.do("POST", "/api/register", login, map[string]string{"X-CSRF-Token": csrf.Token, "Origin": "http://evil.test"}, nil))

	var invalid struct{ Fields map[string]string }
	an.want(422, an.send("POST", "/api/register", `{"email":"nope","password":"short"}`, &invalid))
	if invalid.Fields["email"] == "" || invalid.Fields["password"] == "" {
		t.Fatalf("missing field errors: %v", invalid.Fields)
	}
	an.want(422, an.send("POST", "/api/register", `{"email":"a@b.co","password":"`+strings.Repeat("x", 73)+`"}`, nil))

	an.want(204, an.send("POST", "/api/register", login, nil))
	an.want(422, binh.send("POST", "/api/register", `{"email":"an@example.com","password":"another one"}`, nil))
	an.want(204, binh.send("POST", "/api/register", `{"email":"binh@example.com","password":"another one"}`, nil))

	an.want(204, an.send("POST", "/api/logout", "", nil))
	an.want(401, an.do("GET", "/api/entries", "", nil, nil))
	an.want(422, an.send("POST", "/api/login", `{"email":"an@example.com","password":"wrong password"}`, nil))
	an.want(422, an.send("POST", "/api/login", `{"email":"ghost@example.com","password":"wrong password"}`, nil))
	an.want(204, an.send("POST", "/api/login", login, nil))

	an.want(422, an.send("POST", "/api/entries", `{"term":"  ","translation":"x"}`, nil))
	var created entry
	an.want(201, an.send("POST", "/api/entries", `{"term":" apple ","translation":"quả táo","examples":[{"text":"an apple"}]}`, &created))
	if created.Term != "apple" {
		t.Fatalf("term not trimmed: %q", created.Term)
	}
	if created.ID == "" || created.Translation != "quả táo" || len(created.Examples) != 1 || created.Examples[0].Text != "an apple" {
		t.Fatalf("unexpected entry: %+v", created)
	}

	// Another user can neither see, answer nor delete it.
	var entries []entryView
	an.want(200, binh.do("GET", "/api/entries", "", nil, &entries))
	if len(entries) != 0 {
		t.Fatal("leaked another user's entries")
	}
	an.want(404, binh.send("POST", "/api/review/"+created.ID, `{"rating":3}`, nil))
	an.want(404, binh.send("DELETE", "/api/entries/"+created.ID, "", nil))

	var q reviewQueue
	an.want(200, an.do("GET", "/api/review", "", nil, &q))
	if q.Entry == nil || q.Entry.Term != "apple" || q.Counts.New != 1 || len(q.Intervals) != 4 {
		t.Fatalf("unexpected queue: %+v", q)
	}
	an.want(422, an.send("POST", "/api/review/"+created.ID, `{"rating":0}`, nil))
	an.want(422, an.send("POST", "/api/review/"+created.ID, `{"rating":5}`, nil))
	q = reviewQueue{}
	an.want(200, an.send("POST", "/api/review/"+created.ID, `{"rating":4}`, &q))
	if q.Entry != nil {
		t.Fatalf("an easy entry should be done for today: %+v", q)
	}
	an.want(204, an.send("DELETE", "/api/entries/"+created.ID, "", nil))
}

func TestQueue(t *testing.T) {
	a, ctx := newTestApp(t), context.Background()
	now := time.Date(2030, 1, 10, 12, 0, 0, 0, time.UTC)

	if _, err := a.db.Exec(ctx, `
		INSERT INTO users (email, password_hash) VALUES ('a', '');
		INSERT INTO entries (id, owner_id, term, translation, collection, position)
		SELECT 'new' || n, 1, 'new' || n, '', 'personal', n FROM generate_series(1, 25) n;
		INSERT INTO entries (id, owner_id, term, translation, collection, position) VALUES
			('tonight', 1, 'tonight', '', 'personal', 26),
			('tomorrow', 1, 'tomorrow', '', 'personal', 27);
		INSERT INTO progress (user_id, entry_id, card_type, state, stability, difficulty, last_review, due) VALUES
			(1, 'tonight', 'recognition', 2, 5, 5, '2030-01-05', '2030-01-10 23:00Z'),
			(1, 'tomorrow', 'recognition', 2, 5, 5, '2030-01-05', '2030-01-11 00:00Z')`); err != nil {
		t.Fatal(err)
	}
	next := func(at time.Time, term string, counts queueCounts) reviewQueue {
		t.Helper()
		q, err := a.queue(ctx, 1, at)
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		if q.Entry != nil {
			got = q.Entry.Term
		}
		if got != term || q.Counts != counts {
			t.Fatalf("got %q %+v, want %q %+v", got, q.Counts, term, counts)
		}
		return q
	}
	rate := func(q reviewQueue, rating fsrs.Rating, at time.Time) {
		t.Helper()
		if err := a.answer(ctx, 1, q.Entry.ID, rating, at); err != nil {
			t.Fatal(err)
		}
	}

	// Reviews due later today come before new entries.
	rate(next(now, "tonight", queueCounts{20, 0, 1}), fsrs.Good, now)

	// "Again" returns after a minute, ahead of new entries, but not before it is due.
	rate(next(now, "new1", queueCounts{20, 0, 0}), fsrs.Again, now)
	next(now, "new2", queueCounts{19, 1, 0})
	rate(next(now.Add(2*time.Minute), "new1", queueCounts{19, 1, 0}), fsrs.Easy, now.Add(2*time.Minute))

	// The daily limit stops new entries at 20.
	for i := 19; i > 1; i-- {
		q, err := a.queue(ctx, 1, now)
		if err != nil || q.Counts.New != i {
			t.Fatalf("new left %d, want %d (%v)", q.Counts.New, i, err)
		}
		rate(q, fsrs.Easy, now)
	}
	// With nothing else left, a learning step is shown early.
	rate(next(now, "new20", queueCounts{1, 0, 0}), fsrs.Good, now)
	rate(next(now, "new20", queueCounts{0, 1, 0}), fsrs.Easy, now)
	next(now, "", queueCounts{0, 0, 0})

	// The next day brings the remaining new entries and the reviews: "new1" was
	// forgotten once, so it comes back after a single day.
	next(now.AddDate(0, 0, 1), "tomorrow", queueCounts{5, 0, 2})
	var due string
	if err := a.db.QueryRow(ctx, `SELECT string_agg(e.term, ',' ORDER BY p.due) FROM entries e
		JOIN progress p ON p.entry_id = e.id
		WHERE p.state = 2 AND p.due < '2030-01-12Z'`).Scan(&due); err != nil || due != "tomorrow,new1" {
		t.Fatalf("due tomorrow: %q (%v)", due, err)
	}

	var logs int
	if err := a.db.QueryRow(ctx, `SELECT count(*) FROM review_logs`).Scan(&logs); err != nil || logs != 23 {
		t.Fatalf("%d review logs, want 23 (%v)", logs, err)
	}
}

func TestUpgradePreservesEntriesAndDowngradeRestoresWords(t *testing.T) {
	ctx := context.Background()
	databaseURL := newTestDatabase(t)
	db, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	source, err := iofs.New(migrations, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	driver, err := migratepgx.WithInstance(stdlib.OpenDBFromPool(db), &migratepgx.Config{})
	if err != nil {
		t.Fatal(err)
	}
	m, err := migrate.NewWithInstance("iofs", source, "pgx5", driver)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Steps(1); err != nil {
		t.Fatal(err)
	}
	m.Close()
	hash, err := bcrypt.GenerateFromPassword([]byte("correct horse"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO users (email, password_hash) VALUES ('a@example.com', $1)`, string(hash)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `
		INSERT INTO words (user_id, term, meaning, example)
		SELECT 1, 'new' || n, 'bản dịch', 'example ' || n FROM generate_series(1, 21) n`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `
		INSERT INTO words (user_id, term, meaning, example, due, stability, difficulty, state, last_review)
		VALUES (1, 'review due', 'ôn tập', 'review example', now() - interval '1 hour', 5, 5, 2, now() - interval '2 days');
		INSERT INTO review_logs (word_id, rating, state, due, stability, difficulty, scheduled_days, remaining_steps, reviewed_at)
		SELECT id, 3, 0, due, stability, difficulty, scheduled_days, remaining_steps, now()
		FROM words WHERE term LIKE 'new%' AND id <= 19`); err != nil {
		t.Fatal(err)
	}

	// Opening the app on the v1 database applies the embedded upgrade migrations.
	app, err := newApp(ctx, databaseURL, "http://frontend.test", time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(app.routes())
	defer srv.Close()
	an := newClient(t, srv)
	an.want(204, an.send("POST", "/api/login", `{"email":"a@example.com","password":"correct horse"}`, nil))

	var entries []entryView
	an.want(200, an.do("GET", "/api/entries", "", nil, &entries))
	if len(entries) != 22 {
		t.Fatalf("upgrade returned %d entries, want 22", len(entries))
	}
	if entries[0].Entry.Term != "review due" || entries[1].Entry.Term != "new21" || entries[0].Entry.SchemaVersion != 1 || entries[0].Entry.ID == "" {
		t.Fatalf("upgrade changed entry order or contract shape: first=%+v second=%+v", entries[0], entries[1])
	}
	var migrated entry
	for _, got := range entries {
		if got.Entry.Term == "new1" {
			migrated = got.Entry
		}
	}
	if migrated.ID != "1" || migrated.Translation != "bản dịch" || len(migrated.Examples) != 1 || migrated.Examples[0].Text != "example 1" {
		t.Fatalf("legacy entry mapping lost contract content: %+v", migrated)
	}
	var q reviewQueue
	an.want(200, an.do("GET", "/api/review", "", nil, &q))
	if q.Entry == nil || q.Entry.Term != "review due" || q.Counts != (queueCounts{1, 0, 1}) {
		t.Fatalf("upgrade lost schedule or review history: %+v", q)
	}

	down, err := os.ReadFile("migrations/000002_entries_progress.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.db.Exec(ctx, string(down)); err != nil {
		t.Fatal(err)
	}
	var words, logs int
	if err := app.db.QueryRow(ctx, `SELECT count(*) FROM words`).Scan(&words); err != nil || words != 22 {
		t.Fatalf("downgrade restored %d private entries as words (%v)", words, err)
	}
	if err := app.db.QueryRow(ctx, `SELECT count(*) FROM review_logs`).Scan(&logs); err != nil || logs != 19 {
		t.Fatalf("downgrade restored %d recognition reviews (%v)", logs, err)
	}
}
