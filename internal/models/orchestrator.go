package models

import "time"

type Status string

const (
	StatusQueued  Status = "queued"
	StatusRunning Status = "running"
	StatusSuccess Status = "success"
	StatusFailed  Status = "failed"
)

type Trigger string

const (
	TriggerCron   Trigger = "cron"
	TriggerManual Trigger = "manual"
)

type Store struct {
	PlaceID    string    `db:"place_id"`
	Name       string    `db:"name"`
	Enabled    bool      `db:"enabled"`
	Street     string    `db:"street"` // with house number
	PostalCode string    `db:"postal_code"`
	City       string    `db:"city"`
	Latitude   float64   `db:"latitude"`
	Longitude  float64   `db:"longitude"`
	Notes      *string   `db:"notes"`
	CreatedAt  time.Time `db:"created_at"`
	UpdatedAt  time.Time `db:"updated_at"`
}

type Schedule struct {
	ID              int64      `db:"id"`
	PlaceID         string     `db:"place_id"`
	Cron            string     `db:"cron"`     // 5-field cron expression
	Timezone        string     `db:"timezone"` // IANA zone the cron is evaluated in
	Enabled         bool       `db:"enabled"`
	LastTriggeredAt *time.Time `db:"last_triggered_at"`
	CreatedAt       time.Time  `db:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at"`
}

type Execution struct {
	ID         int64      `db:"id"`
	ScheduleID *int64     `db:"schedule_id"` // nil for a manual start
	PlaceID    string     `db:"place_id"`
	Trigger    Trigger    `db:"trigger"`
	Status     Status     `db:"status"`
	QueuedAt   time.Time  `db:"queued_at"`
	StartedAt  *time.Time `db:"started_at"` // nil while queued
	FinishedAt *time.Time `db:"finished_at"`
	Error      *string    `db:"error"`
	ExecutionStats
}

type ExecutionStats struct {
	Products       *int64  `db:"products"`
	Prices         *int64  `db:"prices"` // products the store sells
	Promotions     *int64  `db:"promotions"`
	Requests       *int64  `db:"requests"`
	FailedRequests *int64  `db:"failed_requests"`
	CookieReloads  *int64  `db:"cookie_reloads"`
	BandwidthBytes *int64  `db:"bandwidth_bytes"`
	OutputKey      *string `db:"output_key"` // e.g. products/605/2026-12-04-08-00-00.json
}
