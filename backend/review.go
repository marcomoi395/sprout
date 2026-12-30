package main

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/open-spaced-repetition/go-fsrs/v4"
)

// Anki's default daily limit of new cards.
const newPerDay = 20

type queueCounts struct {
	New      int `json:"new"`
	Learning int `json:"learning"`
	Review   int `json:"review"`
}

type reviewQueue struct {
	Word *word `json:"word"` // null when the day is done
	// Seconds until the word comes back, per rating (1 again, 2 hard, 3 good, 4 easy).
	Intervals map[fsrs.Rating]int64 `json:"intervals"`
	Counts    queueCounts           `json:"counts"`
}

func (a *app) nextReview(w http.ResponseWriter, r *http.Request) {
	queue, err := a.queue(r.Context(), a.userID(r), time.Now())
	if err != nil {
		serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, queue)
}

func (a *app) answerReview(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var in struct {
		Rating fsrs.Rating `json:"rating" validate:"min=1,max=4"`
	}
	if !readInput(w, r, &in) {
		return
	}
	err := a.answer(r.Context(), a.userID(r), id, in.Rating, time.Now())
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Không tìm thấy từ này")
		return
	} else if err != nil {
		serverError(w, r, err)
		return
	}
	a.nextReview(w, r)
}

// queue picks the next word in Anki's order: learning steps that are due, then
// reviews due today, then new words up to the daily limit, then learning steps
// that are not due yet (at most 10 minutes early with the default FSRS steps).
func (a *app) queue(ctx context.Context, userID int64, now time.Time) (reviewQueue, error) {
	var q reviewQueue
	local := now.In(a.location)
	dayStart := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, a.location)
	dayEnd := dayStart.AddDate(0, 0, 1)

	err := a.db.QueryRow(ctx, `
		SELECT least(
		           count(*) FILTER (WHERE state = 0),
		           greatest(0, $4 - (
		               SELECT count(*) FROM review_logs l JOIN words w ON w.id = l.word_id
		               WHERE w.user_id = $1 AND l.state = 0 AND l.reviewed_at >= $2))),
		       count(*) FILTER (WHERE state IN (1, 3)),
		       count(*) FILTER (WHERE state = 2 AND due < $3)
		FROM words WHERE user_id = $1`,
		userID, dayStart, dayEnd, newPerDay).Scan(&q.Counts.New, &q.Counts.Learning, &q.Counts.Review)
	if err != nil {
		return q, err
	}

	var next word
	card, err := scanCard(a.db.QueryRow(ctx, `
		SELECT `+cardColumns+`, id, term, meaning, example FROM words
		WHERE user_id = $1
		  AND (state IN (1, 3) OR (state = 2 AND due < $3) OR (state = 0 AND $4))
		ORDER BY CASE WHEN state IN (1, 3) AND due <= $2 THEN 0
		              WHEN state = 2 THEN 1
		              WHEN state = 0 THEN 2
		              ELSE 3 END, due, id
		LIMIT 1`, userID, now, dayEnd, q.Counts.New > 0),
		&next.ID, &next.Term, &next.Meaning, &next.Example)
	if errors.Is(err, pgx.ErrNoRows) {
		return q, nil
	} else if err != nil {
		return q, err
	}
	next.State, next.Due = card.State, card.Due
	q.Word = &next

	outcomes, err := a.fsrs.Repeat(card, now)
	if err != nil {
		return q, err
	}
	q.Intervals = map[fsrs.Rating]int64{}
	for rating, outcome := range outcomes {
		q.Intervals[rating] = int64(outcome.Card.Due.Sub(now).Seconds())
	}
	return q, nil
}

// answer reschedules a word and logs the review. It returns pgx.ErrNoRows if
// the user has no such word.
func (a *app) answer(ctx context.Context, userID, wordID int64, rating fsrs.Rating, now time.Time) error {
	return pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		card, err := scanCard(tx.QueryRow(ctx,
			`SELECT `+cardColumns+` FROM words WHERE id = $1 AND user_id = $2 FOR UPDATE`, wordID, userID))
		if err != nil {
			return err
		}
		result, err := a.fsrs.Next(card, now, rating)
		if err != nil {
			return err
		}

		c := result.Card
		if _, err := tx.Exec(ctx, `
			UPDATE words SET due = $2, stability = $3, difficulty = $4, scheduled_days = $5, reps = $6,
			                 lapses = $7, state = $8, remaining_steps = $9, last_review = $10
			WHERE id = $1`,
			wordID, c.Due, c.Stability, c.Difficulty, c.ScheduledDays, c.Reps,
			c.Lapses, c.State, c.RemainingSteps, c.LastReview); err != nil {
			return err
		}

		l := result.ReviewLog
		_, err = tx.Exec(ctx, `
			INSERT INTO review_logs (word_id, rating, state, due, stability, difficulty,
			                         scheduled_days, remaining_steps, reviewed_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
			wordID, l.Rating, l.State, l.Due, l.Stability, l.Difficulty,
			l.ScheduledDays, l.RemainingSteps, l.Review)
		return err
	})
}

const cardColumns = `due, stability, difficulty, scheduled_days, reps, lapses, state, remaining_steps, last_review`

// scanCard reads cardColumns, then any further columns into extra.
func scanCard(row pgx.Row, extra ...any) (fsrs.Card, error) {
	var c fsrs.Card
	var lastReview *time.Time
	err := row.Scan(append([]any{&c.Due, &c.Stability, &c.Difficulty, &c.ScheduledDays, &c.Reps,
		&c.Lapses, &c.State, &c.RemainingSteps, &lastReview}, extra...)...)
	if lastReview != nil {
		c.LastReview = *lastReview
	}
	return c, err
}
