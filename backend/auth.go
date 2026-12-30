package main

import (
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

const (
	bcryptCost      = 12
	uniqueViolation = "23505" // Postgres error code
)

// Compared against when the email is unknown, so response time does not reveal which emails exist.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy"), bcryptCost)

type credentials struct {
	Email    string `json:"email" validate:"required,max=254,email"`
	Password string `json:"password" validate:"required,min=8"`
}

func (c *credentials) normalize() {
	c.Email = strings.ToLower(strings.TrimSpace(c.Email))
}

func (a *app) register(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if !readInput(w, r, &in) {
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcryptCost)
	if errors.Is(err, bcrypt.ErrPasswordTooLong) {
		writeFieldErrors(w, map[string]string{"password": "Mật khẩu quá dài (tối đa 72 byte)"})
		return
	} else if err != nil {
		serverError(w, r, err)
		return
	}

	var id int64
	err = a.db.QueryRow(r.Context(),
		`INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id`, in.Email, string(hash)).Scan(&id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		writeFieldErrors(w, map[string]string{"email": "Email này đã được đăng ký"})
		return
	} else if err != nil {
		serverError(w, r, err)
		return
	}
	a.startSession(w, r, id)
}

func (a *app) login(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if !readInput(w, r, &in) {
		return
	}
	var id int64
	hash := string(dummyHash)
	err := a.db.QueryRow(r.Context(),
		`SELECT id, password_hash FROM users WHERE email = $1`, in.Email).Scan(&id, &hash)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		serverError(w, r, err)
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil || id == 0 {
		writeFieldErrors(w, map[string]string{"password": "Email hoặc mật khẩu không đúng"})
		return
	}
	a.startSession(w, r, id)
}

func (a *app) startSession(w http.ResponseWriter, r *http.Request, userID int64) {
	// A fresh token on login prevents session fixation.
	if err := a.sessions.RenewToken(r.Context()); err != nil {
		serverError(w, r, err)
		return
	}
	a.sessions.Put(r.Context(), "userID", userID)
	w.WriteHeader(http.StatusNoContent)
}

func (a *app) logout(w http.ResponseWriter, r *http.Request) {
	if err := a.sessions.Destroy(r.Context()); err != nil {
		serverError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
