package main

import (
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
)

type entryExample struct {
	Text        string `json:"text" validate:"required,max=1000"`
	Translation string `json:"translation,omitempty"`
}

type entrySource struct {
	Collection string `json:"collection"`
}

type entryInput struct {
	Term        string         `json:"term" validate:"required,max=200"`
	Translation string         `json:"translation" validate:"required,max=1000"`
	Examples    []entryExample `json:"examples,omitempty" validate:"dive"`
}

func (in *entryInput) normalize() {
	in.Term = strings.TrimSpace(in.Term)
	in.Translation = strings.TrimSpace(in.Translation)
	if in.Examples == nil {
		in.Examples = []entryExample{}
	}
	for i := range in.Examples {
		in.Examples[i].Text = strings.TrimSpace(in.Examples[i].Text)
		in.Examples[i].Translation = strings.TrimSpace(in.Examples[i].Translation)
	}
}

type entry struct {
	SchemaVersion int            `json:"schemaVersion"`
	ID            string         `json:"id"`
	Term          string         `json:"term"`
	Translation   string         `json:"translation"`
	Examples      []entryExample `json:"examples,omitempty"`
	Source        entrySource    `json:"source"`
}

type entryRow struct {
	ID          string
	Term        string
	Translation string
	Examples    []entryExample
	Collection  string
}

func (row entryRow) content() entry {
	return entry{1, row.ID, row.Term, row.Translation, row.Examples, entrySource{row.Collection}}
}

// shortcut: returns every entry at once, paginate when a user has more than a few thousand.
func (a *app) listEntries(w http.ResponseWriter, r *http.Request) {
	rows, err := a.db.Query(r.Context(), `
		SELECT id, term, translation, examples, collection
		FROM entries WHERE owner_id = $1 ORDER BY position DESC`, a.userID(r))
	if err != nil {
		serverError(w, r, err)
		return
	}
	entries, err := pgx.CollectRows(rows, pgx.RowToStructByPos[entryRow])
	if err != nil {
		serverError(w, r, err)
		return
	}
	content := make([]entry, len(entries))
	for i, row := range entries {
		content[i] = row.content()
	}
	writeJSON(w, http.StatusOK, content)
}

func (a *app) createEntry(w http.ResponseWriter, r *http.Request) {
	var in entryInput
	if !readInput(w, r, &in) {
		return
	}
	rows, err := a.db.Query(r.Context(), `
		INSERT INTO entries (id, owner_id, term, translation, examples, collection)
		VALUES (gen_random_uuid()::text, $1, $2, $3, $4, 'personal')
		RETURNING id, term, translation, examples, collection`,
		a.userID(r), in.Term, in.Translation, in.Examples)
	if err != nil {
		serverError(w, r, err)
		return
	}
	row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[entryRow])
	if err != nil {
		serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, row.content())
}

func (a *app) deleteEntry(w http.ResponseWriter, r *http.Request) {
	tag, err := a.db.Exec(r.Context(), `DELETE FROM entries WHERE id = $1 AND owner_id = $2`, r.PathValue("id"), a.userID(r))
	if err != nil {
		serverError(w, r, err)
		return
	}
	if tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "Không tìm thấy mục từ này")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
