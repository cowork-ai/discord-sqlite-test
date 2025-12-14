package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"net/url"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	ctx := context.Background()
	rw, ro, err := newSQLiteDBs(ctx, "./test.db")
	if err != nil {
		log.Fatal(err)
	}
	defer ro.Close()
	defer rw.Close()
	if _, err := rw.ExecContext(
		ctx,
		"CREATE TABLE IF NOT EXISTS foos(uuid TEXT NOT NULL UNIQUE, version TEXT, last_seen INTEGER)",
	); err != nil {
		log.Fatal(err)
	}
	http.HandleFunc(
		"POST /foos",
		func(w http.ResponseWriter, r *http.Request) {
			if _, err := rw.ExecContext(
				r.Context(),
				`INSERT INTO foos(uuid, version, last_seen) VALUES(?, ?, unixepoch())
				ON CONFLICT(uuid) DO UPDATE
				SET version = excluded.version, last_seen = excluded.last_seen`,
				r.FormValue("uuid"),
				r.FormValue("version"),
			); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusOK)
		})
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func newSQLiteDBs(ctx context.Context, fname string) (*sql.DB, *sql.DB, error) {
	u := url.URL{Scheme: "file", Opaque: fname}
	q := u.Query()
	q.Set("mode", "rwc")
	q.Set("_foreign_keys", "true")
	q.Set("_journal_mode", "WAL")
	q.Set("_synchronous", "NORMAL")
	q.Set("_txlock", "immediate")
	u.RawQuery = q.Encode()
	rwc, err := sql.Open("sqlite3", u.String())
	if err != nil {
		return nil, nil, err
	}
	rwc.SetMaxOpenConns(1)
	// Ping to force creation of the SQLite file.
	if err := rwc.PingContext(ctx); err != nil {
		return nil, nil, err
	}
	if _, err := rwc.ExecContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)"); err != nil {
		return nil, nil, err
	}
	q.Set("mode", "ro")
	u.RawQuery = q.Encode()
	ro, err := sql.Open("sqlite3", u.String())
	if err != nil {
		return nil, nil, err
	}
	if err := ro.PingContext(ctx); err != nil {
		return nil, nil, err
	}
	return rwc, ro, nil
}
