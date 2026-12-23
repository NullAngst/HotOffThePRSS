package scheduler

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/NullAngst/HotOffThePRSS/internal/config"
	"github.com/NullAngst/HotOffThePRSS/internal/state"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

const (
	tickEvery      = 3 * time.Second // how often the loop looks for due feeds
	lockRetryEvery = 5 * time.Second
	pruneEvery     = 600
	// minRecheck is the shortest gap between two checks of one feed, even
	// when forced or when the result could not be saved. Stops hot loops.
	minRecheck = 5
)

func logf(format string, args ...any) { log.Printf(format, args...) }

// workers is PRSS_WORKERS: feeds checked in parallel.
func workers() int {
	if n, err := strconv.Atoi(os.Getenv("PRSS_WORKERS")); err == nil && n > 0 {
		return n
	}
	return 4
}

// Scheduler runs the loop.
type Scheduler struct {
	stopCh    chan struct{}
	stopOnce  sync.Once
	done      chan struct{}
	sem       chan struct{}
	wg        sync.WaitGroup
	mu        sync.Mutex
	inflight  map[string]bool
	started   map[string]float64 // feed id -> start of its last check
	lastPrune float64
}

// New makes a scheduler; Run starts it.
func New() *Scheduler {
	return &Scheduler{stopCh: make(chan struct{}), done: make(chan struct{}), sem: make(chan struct{}, workers()),
		inflight: map[string]bool{}, started: map[string]float64{}}
}

// Stop asks the loop to finish the checks in progress and return.
func (s *Scheduler) Stop() {
	s.stopOnce.Do(func() {
		stopping.Store(true)
		close(s.stopCh)
	})
}

// Done is closed once Run has returned.
func (s *Scheduler) Done() <-chan struct{} { return s.done }

func (s *Scheduler) wait(d time.Duration) bool {
	select {
	case <-s.stopCh:
		return false
	case <-time.After(d):
		return true
	}
}

// Run checks feeds until Stop. Only one scheduler runs per data folder; a
// second one waits until the first stops.
func (s *Scheduler) Run() {
	defer close(s.done)
	lock := storage.SchedulerLock()
	if lock == nil {
		log.Print("Another scheduler is already using this data directory; waiting for it to stop.")
		for lock == nil {
			if !s.wait(lockRetryEvery) {
				return
			}
			lock = storage.SchedulerLock()
		}
	}
	defer lock.Close()
	log.Printf("Scheduler started. Data dir: %s, workers: %d", storage.DataDir, cap(s.sem))
	if db, err := storage.DB(); err == nil {
		_ = state.ClearCheckingFlags(db)
	}
	for {
		if err := s.tick(); err != nil {
			log.Printf("Scheduler tick failed: %v", err)
		}
		if !s.wait(tickEvery) {
			break
		}
	}
	s.wg.Wait()
	if db, err := storage.DB(); err == nil {
		_ = state.ClearCheckingFlags(db)
	}
	log.Print("Scheduler stopped.")
}

func (s *Scheduler) due(f config.Feed, st state.FeedState, now float64) bool {
	if now-s.started[f.ID] < minRecheck {
		return false
	}
	if st.ForceRequested != nil || (st.DigestForce != nil && *st.DigestForce != 0) {
		return true
	}
	if st.DigestContinue != nil && *st.DigestContinue != 0 && f.Active {
		return true // a long digest still catching up
	}
	if !f.Active {
		return false
	}
	// The in-memory start time also counts, so a check whose result could
	// not be saved is not retried every few seconds.
	last := max(derefF(st.LastChecked), s.started[f.ID])
	return now-last >= float64(f.UpdateInterval)
}

func (s *Scheduler) tick() error {
	db, err := storage.DB()
	if err != nil {
		return err
	}
	cfg, err := config.Load(true)
	if err != nil {
		// Never prune state from a config that could not be read.
		log.Printf("config.json unreadable (%v); skipping this cycle", err)
		return state.Heartbeat(db)
	}
	if err := state.Heartbeat(db); err != nil {
		return err
	}
	if storage.Now()-s.lastPrune > pruneEvery {
		if err := state.PruneState(cfg); err != nil {
			log.Printf("Pruning state failed: %v", err)
		}
		s.lastPrune = storage.Now()
	}
	states, err := state.FeedStates(db)
	if err != nil {
		return err
	}
	now := storage.Now()
	for _, f := range cfg.Feeds {
		if !s.due(f, states[f.ID], now) {
			continue
		}
		s.mu.Lock()
		if s.inflight[f.ID] {
			s.mu.Unlock()
			continue
		}
		s.inflight[f.ID] = true
		s.mu.Unlock()
		s.started[f.ID] = now
		s.wg.Add(1)
		go s.runOne(f, cfg.Alerts)
	}
	if len(s.started) > 2*len(cfg.Feeds)+50 {
		live := map[string]bool{}
		for _, f := range cfg.Feeds {
			live[f.ID] = true
		}
		for id := range s.started {
			if !live[id] {
				delete(s.started, id)
			}
		}
	}
	return nil
}

func (s *Scheduler) runOne(f config.Feed, alerts config.Alerts) {
	defer s.wg.Done()
	defer func() {
		s.mu.Lock()
		delete(s.inflight, f.ID)
		s.mu.Unlock()
	}()
	select {
	case s.sem <- struct{}{}:
	case <-s.stopCh:
		return // queued checks are dropped on stop
	}
	defer func() { <-s.sem }()
	defer func() {
		if r := recover(); r != nil {
			s.recordFailure(f, alerts, fmt.Errorf("panic: %v", r))
		}
	}()
	if err := CheckFeed(f, alerts); err != nil {
		s.recordFailure(f, alerts, err)
	}
}

// recordFailure ends a check that broke off. It counts as a failed check, so
// a feed that keeps doing this raises an alert like any other.
func (s *Scheduler) recordFailure(f config.Feed, alerts config.Alerts, err error) {
	log.Printf("[%s] unexpected error: %v", f.Name, err)
	db, dbErr := storage.DB()
	if dbErr != nil {
		return
	}
	now := storage.Now()
	_ = state.UpdateFeedState(db, f.ID, state.Fields{"checking_since": nil, "last_checked": now,
		"error": "Internal error; the details are in the log"})
	_ = state.TrackIssues(db, f.ID, now, true, nil)
	checkAlerts(f, now, alerts)
}
