package main

import (
	"cmp"
	"context"
	"embed"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/alexedwards/scs/pgxstore"
	"github.com/alexedwards/scs/v2"
	"github.com/golang-migrate/migrate/v4"
	migratepgx "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/open-spaced-repetition/go-fsrs/v4"
)

//go:embed migrations/*.sql
var migrations embed.FS

type app struct {
	db       *pgxpool.Pool
	sessions *scs.SessionManager
	fsrs     *fsrs.FSRS
	origin   string         // public URL of the frontend, e.g. https://sprout.example.com
	location *time.Location // decides when a study day starts
}

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	location, err := time.LoadLocation(cmp.Or(os.Getenv("APP_TIMEZONE"), "Asia/Ho_Chi_Minh"))
	if err != nil {
		return err
	}
	a, err := newApp(
		context.Background(),
		cmp.Or(os.Getenv("DATABASE_URL"), "postgres://sprout:sprout@localhost:5433/sprout"),
		cmp.Or(os.Getenv("APP_ORIGIN"), "http://localhost:3000"),
		location,
	)
	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr:         cmp.Or(os.Getenv("ADDR"), "localhost:8080"),
		Handler:      a.routes(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  time.Minute,
	}
	slog.Info("listening", "addr", srv.Addr)
	return srv.ListenAndServe()
}

func newApp(ctx context.Context, databaseURL, origin string, location *time.Location) (*app, error) {
	db, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}
	if err := migrateUp(db); err != nil {
		db.Close()
		return nil, err
	}

	sessions := scs.New()
	sessions.Store = pgxstore.New(db)
	sessions.Lifetime = 30 * 24 * time.Hour
	sessions.Cookie.Secure = strings.HasPrefix(origin, "https://")

	return &app{db, sessions, fsrs.NewFSRS(fsrs.DefaultParam()), origin, location}, nil
}

func migrateUp(db *pgxpool.Pool) error {
	source, err := iofs.New(migrations, "migrations")
	if err != nil {
		return err
	}
	driver, err := migratepgx.WithInstance(stdlib.OpenDBFromPool(db), &migratepgx.Config{})
	if err != nil {
		return err
	}
	m, err := migrate.NewWithInstance("iofs", source, "pgx5", driver)
	if err != nil {
		return err
	}
	defer m.Close()
	if err := m.Up(); !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	return nil
}
