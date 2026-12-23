package models

import "time"

type Mode string

const (
	ModeScrapeOnly               Mode = "scrape_only"
	ModeScrapeAndInsert          Mode = "scrape_and_insert"
	ModeScrapeAndBasicCompare    Mode = "scrape_and_basic_compare"
	ModeScrapeAndAdvancedCompare Mode = "scrape_and_advanced_compare"
)

type Job string

const (
	JobScraper  Job = "scraper"
	JobComparer Job = "comparer"
	JobInserter Job = "inserter"
	JobPP       Job = "pp"
)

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
	PlaceID   string    `db:"place_id"`
	Name      string    `db:"name"`
	Enabled   bool      `db:"enabled"`
	Notes     *string   `db:"notes"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

type Schedule struct {
	ID              int64      `db:"id"`
	PlaceID         string     `db:"place_id"`
	Mode            Mode       `db:"mode"`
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
	Mode       Mode       `db:"mode"`
	Trigger    Trigger    `db:"trigger"`
	Status     Status     `db:"status"`
	QueuedAt   time.Time  `db:"queued_at"`
	StartedAt  *time.Time `db:"started_at"` // nil while queued
	FinishedAt *time.Time `db:"finished_at"`
	Error      *string    `db:"error"`
}

func (e Execution) Duration() *time.Duration {
	if e.StartedAt == nil {
		return nil
	}
	return duration(*e.StartedAt, e.FinishedAt)
}

type Run struct {
	ID          int64      `db:"id"`
	ExecutionID *int64     `db:"execution_id"` // nil for a job started outside the orchestrator
	PlaceID     string     `db:"place_id"`
	Job         Job        `db:"job"`
	Status      Status     `db:"status"`
	StartedAt   time.Time  `db:"started_at"`
	FinishedAt  *time.Time `db:"finished_at"`
	Error       *string    `db:"error"`
	RunStats
}

func (r Run) Duration() *time.Duration {
	return duration(r.StartedAt, r.FinishedAt)
}

type RunStats struct {
	Products       *int64  `db:"products"`
	Promotions     *int64  `db:"promotions"`
	Requests       *int64  `db:"requests"`
	FailedRequests *int64  `db:"failed_requests"`
	CookieReloads  *int64  `db:"cookie_reloads"`
	BandwidthBytes *int64  `db:"bandwidth_bytes"`
	OutputKey      *string `db:"output_key"` // e.g. products/605/2026-12-04-08-00-00.json
}

func duration(start time.Time, end *time.Time) *time.Duration {
	if end == nil {
		return nil
	}
	d := end.Sub(start)
	return &d
}
