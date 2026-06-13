package scheduler

import (
	"database/sql"
	"log/slog"
	"time"

	"github.com/roman-kulish/chore-bounty/internal/config"
)

// Scheduler runs periodic background jobs.
type Scheduler struct {
	cfg     *config.Config
	db      *sql.DB
	dataDir string
	stop    chan struct{}
	done    chan struct{}
}

// New creates a new Scheduler. Call Start() to begin background processing.
func New(cfg *config.Config, db *sql.DB, dataDir string) *Scheduler {
	return &Scheduler{
		cfg:     cfg,
		db:      db,
		dataDir: dataDir,
		stop:    make(chan struct{}),
		done:    make(chan struct{}),
	}
}

// Start launches the background goroutine.
func (s *Scheduler) Start() {
	go s.run()
	slog.Info("scheduler started")
}

// Stop gracefully shuts down the scheduler.
func (s *Scheduler) Stop() {
	close(s.stop)
	<-s.done
	slog.Info("scheduler stopped")
}

func (s *Scheduler) run() {
	defer close(s.done)

	// Run immediately on start, then on a regular tick.
	s.tick()

	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.tick()
		case <-s.stop:
			return
		}
	}
}

// tick runs all scheduled jobs. Called once per minute.
func (s *Scheduler) tick() {
	now := time.Now()

	if err := s.lockExpiredWeeks(now); err != nil {
		slog.Error("scheduler: lockExpiredWeeks", "error", err)
	}

	if err := s.expireWishlistItems(now); err != nil {
		slog.Error("scheduler: expireWishlistItems", "error", err)
	}
}

// lockExpiredWeeks transitions any active week whose end_date has passed to
// pending_review status. A new week is created if none exists for the current period.
//
// TODO (Phase 4): full implementation — create new week from templates,
// trigger async AI summary generation for the locked week.
func (s *Scheduler) lockExpiredWeeks(now time.Time) error {
	today := now.Format("2006-01-02")

	result, err := s.db.Exec(`
		UPDATE weeks
		SET status = 'pending_review', locked_at = CURRENT_TIMESTAMP
		WHERE status = 'active'
		  AND end_date < ?
		  AND locked_at IS NULL
	`, today)
	if err != nil {
		return err
	}

	n, _ := result.RowsAffected()
	if n > 0 {
		slog.Info("scheduler: locked expired weeks", "count", n)
		// TODO (Phase 4): for each locked week, spawn AI summary generation
		// and ensure a new active week exists.
	}

	return nil
}

// expireWishlistItems soft-deletes wishlist items that have passed their expiry date.
//
// TODO (Phase 5): full implementation.
func (s *Scheduler) expireWishlistItems(now time.Time) error {
	result, err := s.db.Exec(`
		UPDATE wishlist_items
		SET removed_at = CURRENT_TIMESTAMP, removed_by = '__system__'
		WHERE removed_at IS NULL
		  AND expires_at <= ?
	`, now.UTC().Format(time.RFC3339))
	if err != nil {
		return err
	}

	n, _ := result.RowsAffected()
	if n > 0 {
		slog.Info("scheduler: expired wishlist items", "count", n)
	}

	return nil
}
