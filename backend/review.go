package main

import (
	"context"
	"errors"
	"net/http"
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
	Entry     *entry                `json:"entry"`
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
	id := r.PathValue("id")
	var in struct {
		Rating fsrs.Rating `json:"rating" validate:"min=1,max=4"`
	}
	if !readInput(w, r, &in) {
		return
	}
	err := a.answer(r.Context(), a.userID(r), id, in.Rating, time.Now())
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Không tìm thấy mục từ này")
		return
	} else if err != nil {
		serverError(w, r, err)
		return
	}
	a.nextReview(w, r)
}

// queue picks the next entry in Anki's order: learning steps that are due, then
// reviews due today, then new entries up to the daily limit, then early learning.
func (a *app) queue(ctx context.Context, userID int64, now time.Time) (reviewQueue, error) {
	var q reviewQueue
	local := now.In(a.location)
	dayStart := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, a.location)
	dayEnd := dayStart.AddDate(0, 0, 1)

	err := a.db.QueryRow(ctx, `
		SELECT least(
		           count(*) FILTER (WHERE p.user_id IS NULL OR p.state = 0),
		           greatest(0, $4 - (
		               SELECT count(*) FROM review_logs l
		               WHERE l.user_id = $1 AND l.card_type = 'recognition'
		                 AND l.state = 0 AND l.reviewed_at >= $2))),
		       count(*) FILTER (WHERE p.state IN (1, 3)),
		       count(*) FILTER (WHERE p.state = 2 AND p.due < $3)
		FROM entries e
		LEFT JOIN progress p ON p.entry_id = e.id AND p.user_id = $1 AND p.card_type = 'recognition'
		WHERE e.owner_id = $1 OR e.owner_id IS NULL`,
		userID, dayStart, dayEnd, newPerDay).Scan(&q.Counts.New, &q.Counts.Learning, &q.Counts.Review)
	if err != nil {
		return q, err
	}

	var row entryRow
	card, err := scanCard(a.db.QueryRow(ctx, `
		SELECT COALESCE(p.due, $2), COALESCE(p.stability, 0), COALESCE(p.difficulty, 0),
		       COALESCE(p.scheduled_days, 0), COALESCE(p.reps, 0), COALESCE(p.lapses, 0),
		       COALESCE(p.state, 0), COALESCE(p.remaining_steps, 0), p.last_review,
		       e.id, e.term, e.translation, e.examples, e.collection
		FROM entries e
		LEFT JOIN progress p ON p.entry_id = e.id AND p.user_id = $1 AND p.card_type = 'recognition'
		WHERE (e.owner_id = $1 OR e.owner_id IS NULL)
		  AND (COALESCE(p.state, 0) IN (1, 3)
		       OR (p.state = 2 AND p.due < $3)
		       OR ((p.user_id IS NULL OR p.state = 0) AND $4))
		ORDER BY CASE WHEN p.state IN (1, 3) AND p.due <= $2 THEN 0
		              WHEN p.state = 2 THEN 1
		              WHEN p.user_id IS NULL OR p.state = 0 THEN 2
		              ELSE 3 END,
		         CASE WHEN p.user_id IS NULL OR p.state = 0 THEN e.position END,
		         p.due, e.position
		LIMIT 1`, userID, now, dayEnd, q.Counts.New > 0),
		&row.ID, &row.Term, &row.Translation, &row.Examples, &row.Collection)
	if errors.Is(err, pgx.ErrNoRows) {
		return q, nil
	} else if err != nil {
		return q, err
	}
	content := row.content()
	q.Entry = &content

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

// answer creates a card's progress on its first answer and logs the old schedule.
func (a *app) answer(ctx context.Context, userID int64, entryID string, rating fsrs.Rating, now time.Time) error {
	return pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO progress (user_id, entry_id, card_type)
			SELECT $1, id, 'recognition' FROM entries
			WHERE id = $2 AND (owner_id = $1 OR owner_id IS NULL)
			ON CONFLICT (user_id, entry_id, card_type) DO NOTHING`, userID, entryID); err != nil {
			return err
		}
		card, err := scanCard(tx.QueryRow(ctx, `
			SELECT p.due, p.stability, p.difficulty, p.scheduled_days, p.reps, p.lapses,
			       p.state, p.remaining_steps, p.last_review
			FROM progress p JOIN entries e ON e.id = p.entry_id
			WHERE p.user_id = $1 AND p.entry_id = $2 AND p.card_type = 'recognition'
			  AND (e.owner_id = $1 OR e.owner_id IS NULL)
			FOR UPDATE OF p`, userID, entryID))
		if err != nil {
			return err
		}
		result, err := a.fsrs.Next(card, now, rating)
		if err != nil {
			return err
		}

		c := result.Card
		if _, err := tx.Exec(ctx, `
			UPDATE progress SET due = $4, stability = $5, difficulty = $6, scheduled_days = $7,
			                    reps = $8, lapses = $9, state = $10, remaining_steps = $11, last_review = $12
			WHERE user_id = $1 AND entry_id = $2 AND card_type = $3`,
			userID, entryID, "recognition", c.Due, c.Stability, c.Difficulty, c.ScheduledDays,
			c.Reps, c.Lapses, c.State, c.RemainingSteps, c.LastReview); err != nil {
			return err
		}

		l := result.ReviewLog
		_, err = tx.Exec(ctx, `
			INSERT INTO review_logs (user_id, entry_id, card_type, rating, state, due, stability, difficulty,
			                         scheduled_days, remaining_steps, reviewed_at)
			VALUES ($1, $2, 'recognition', $3, $4, $5, $6, $7, $8, $9, $10)`,
			userID, entryID, l.Rating, l.State, l.Due, l.Stability, l.Difficulty,
			l.ScheduledDays, l.RemainingSteps, l.Review)
		return err
	})
}

// scanCard reads the FSRS fields first, then any further columns into extra.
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
