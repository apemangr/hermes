package services

import (
	"context"
	"database/sql"
	"time"

	"hermes/internal/models"
	_ "modernc.org/sqlite"
)

// LogStore persists logs into sqlite so the /api/log endpoint can query them.
type LogStore struct {
	db *sql.DB
}

func NewLogStore(path string) (*LogStore, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if err := createSchema(db); err != nil {
		return nil, err
	}
	return &LogStore{db: db}, nil
}

func createSchema(db *sql.DB) error {
	const schema = `
	CREATE TABLE IF NOT EXISTS Log (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		logged DATETIME,
		level TEXT,
		message TEXT,
		logger TEXT,
		exception TEXT
	);
	`
	_, err := db.Exec(schema)
	return err
}

func (s *LogStore) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

func (s *LogStore) Insert(ctx context.Context, entry models.Log) error {
	const stmt = `INSERT INTO Log (logged, level, message, logger, exception) VALUES (?, ?, ?, ?, ?)`
	_, err := s.db.ExecContext(ctx, stmt, entry.Logged, entry.Level, entry.Message, entry.Logger, entry.Exception)
	return err
}

func (s *LogStore) List(ctx context.Context) ([]models.Log, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, logged, level, message, logger, exception FROM Log ORDER BY logged DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var logs []models.Log
	for rows.Next() {
		var l models.Log
		var logged string
		if err := rows.Scan(&l.ID, &logged, &l.Level, &l.Message, &l.Logger, &l.Exception); err != nil {
			return nil, err
		}
		t, err := time.Parse(time.RFC3339Nano, logged)
		if err != nil {
			if ts, err2 := time.Parse("2006-01-02 15:04:05", logged); err2 == nil {
				l.Logged = ts
			} else {
				l.Logged = time.Now()
			}
		} else {
			l.Logged = t
		}
		logs = append(logs, l)
	}
	return logs, nil
}
