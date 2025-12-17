package models

import "time"

type Log struct {
	ID        int64     `db:"id" json:"id"`
	Logged    time.Time `db:"logged" json:"logged"`
	Level     string    `db:"level" json:"level"`
	Message   string    `db:"message" json:"message"`
	Logger    string    `db:"logger" json:"logger"`
	Exception string    `db:"exception" json:"exception"`
}
