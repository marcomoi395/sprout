package main

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/open-spaced-repetition/go-fsrs/v4"
)

type wordInput struct {
	Term    string `json:"term" validate:"required,max=200"`
	Meaning string `json:"meaning" validate:"required,max=1000"`
	Example string `json:"example" validate:"max=1000"`
}

func (in *wordInput) normalize() {
	in.Term = strings.TrimSpace(in.Term)
	in.Meaning = strings.TrimSpace(in.Meaning)
	in.Example = strings.TrimSpace(in.Example)
}

type word struct {
	ID      int64      `json:"id"`
	Term    string     `json:"term"`
	Meaning string     `json:"meaning"`
	Example string     `json:"example"`
	State   fsrs.State `json:"state"`
	Due     time.Time  `json:"due"`
}

// shortcut: returns every word at once, paginate when a user has more than a few thousand.
func (a *app) listWords(w http.ResponseWriter, r *http.Request) {
	rows, _ := a.db.Query(r.Context(),
		`SELECT id, term, meaning, example, state, due FROM words WHERE user_id = $1 ORDER BY id DESC`, a.userID(r))
	words, err := pgx.CollectRows(rows, pgx.RowToStructByPos[word])
	if err != nil {
		serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, words)
}

func (a *app) createWord(w http.ResponseWriter, r *http.Request) {
	var in wordInput
	if !readInput(w, r, &in) {
		return
	}
	rows, _ := a.db.Query(r.Context(),
		`INSERT INTO words (user_id, term, meaning, example) VALUES ($1, $2, $3, $4)
		 RETURNING id, term, meaning, example, state, due`, a.userID(r), in.Term, in.Meaning, in.Example)
	created, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[word])
	if err != nil {
		serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (a *app) deleteWord(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	tag, err := a.db.Exec(r.Context(), `DELETE FROM words WHERE id = $1 AND user_id = $2`, id, a.userID(r))
	if err != nil {
		serverError(w, r, err)
		return
	}
	if tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "Không tìm thấy từ này")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
