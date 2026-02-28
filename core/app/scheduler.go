package app

import (
	"context"
	"sync"
	"time"

	"github.com/rs/zerolog"
)

// ScheduledTask represents a unit of work.
type ScheduledTask struct {
	ID       string
	Interval time.Duration
	Action   func(context.Context) error
	LastRun  time.Time
}

// Scheduler implements models.Scheduler using bucketed tickers and a worker pool.
type Scheduler struct {
	logger zerolog.Logger
	ctx    context.Context
	cancel context.CancelFunc

	// tasks maps ID -> Task
	tasks map[string]*ScheduledTask
	mu    sync.RWMutex

	// buckets maps Interval -> List of IDs
	buckets map[time.Duration][]string
	// tickers maps Interval -> Ticker
	tickers map[time.Duration]*time.Ticker

	// workQueue receives tasks ready to execute
	workQueue chan *ScheduledTask
	// workerCount determines concurrency limit
	workerCount int
	// paused indicates if the scheduler is in idle mode
	paused bool
	// locked indicates if the scheduler is locked (preventing periodic updates)
	locked bool
}

func NewScheduler(logger zerolog.Logger, workerCount int) *Scheduler {
	ctx, cancel := context.WithCancel(context.Background())
	if workerCount <= 0 {
		workerCount = 10 // Default
	}
	s := &Scheduler{
		logger:      logger.With().Str("component", "scheduler").Logger(),
		ctx:         ctx,
		cancel:      cancel,
		tasks:       make(map[string]*ScheduledTask),
		buckets:     make(map[time.Duration][]string),
		tickers:     make(map[time.Duration]*time.Ticker),
		workQueue:   make(chan *ScheduledTask, 1000), // Buffer for spikes
		workerCount: workerCount,
	}
	s.startWorkers()
	return s
}

func (s *Scheduler) startWorkers() {
	s.logger.Info().Int("workers", s.workerCount).Msg("Starting scheduler worker pool")
	for i := 0; i < s.workerCount; i++ {
		go func(workerID int) {
			for {
				select {
				case task := <-s.workQueue:
					s.executeTask(task)
				case <-s.ctx.Done():
					return
				}
			}
		}(i)
	}
}

func (s *Scheduler) executeTask(task *ScheduledTask) {
	// Create a short-lived context for the execution
	// We could make this timeout configurable per task or global
	ctx, cancel := context.WithTimeout(s.ctx, 5*time.Minute)
	defer cancel()

	defer func() {
		if r := recover(); r != nil {
			s.logger.Error().Interface("panic", r).Str("task_id", task.ID).Msg("Panic in scheduled task")
		}
	}()

	if err := task.Action(ctx); err != nil {
		s.logger.Warn().Err(err).Str("task_id", task.ID).Msg("Scheduled task failed")
	} else {
		s.logger.Debug().Str("task_id", task.ID).Msg("Scheduled task completed")
	}
	
	s.mu.Lock()
	task.LastRun = time.Now()
	s.mu.Unlock()
}

func (s *Scheduler) Register(id string, interval time.Duration, task func(context.Context) error, immediate bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tasks[id]; exists {
		s.unregisterInternal(id)
	}

	st := &ScheduledTask{
		ID:       id,
		Interval: interval,
		Action:   task,
	}
	s.tasks[id] = st

	// Add to bucket
	s.addToBucket(interval, id)
	if !s.paused {
		s.ensureTicker(interval)
	}

	if immediate {
		select {
		case s.workQueue <- st:
			s.logger.Debug().Str("task_id", id).Msg("Task queued for immediate execution")
		default:
			s.logger.Warn().Str("task_id", id).Msg("Work queue full, skipping immediate execution")
		}
	}

	s.logger.Debug().Str("task_id", id).Dur("interval", interval).Msg("Task registered")
	return nil
}

func (s *Scheduler) Pause() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.paused {
		return
	}
	s.paused = true
	s.logger.Info().Msg("Pausing scheduler (System Idle)")

	for interval, t := range s.tickers {
		t.Stop()
		delete(s.tickers, interval)
	}
}

func (s *Scheduler) Resume() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.paused {
		return
	}
	s.paused = false
	s.logger.Info().Msg("Resuming scheduler (System Active)")

	for interval := range s.buckets {
		s.ensureTicker(interval)
	}
}

func (s *Scheduler) SetLocked(locked bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.locked = locked
	if locked {
		s.logger.Info().Msg("Scheduler is now LOCKED (Scheduled updates disabled)")
	} else {
		s.logger.Info().Msg("Scheduler is now UNLOCKED (Scheduled updates enabled)")
	}
}

func (s *Scheduler) Unregister(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.unregisterInternal(id)
}

func (s *Scheduler) unregisterInternal(id string) {
	task, exists := s.tasks[id]
	if !exists {
		return
	}
	s.removeFromBucket(task.Interval, id)
	delete(s.tasks, id)
	s.logger.Debug().Str("task_id", id).Msg("Task unregistered")
}

func (s *Scheduler) UpdateInterval(id string, newInterval time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, exists := s.tasks[id]
	if !exists {
		return nil // Or error?
	}

	// Remove from old bucket
	s.removeFromBucket(task.Interval, id)

	// Update task
	task.Interval = newInterval
	
	// Add to new bucket
	s.addToBucket(newInterval, id)
	if !s.paused {
		s.ensureTicker(newInterval)
	}
	
	return nil
}

// Internal helpers (must be called with lock held)

func (s *Scheduler) addToBucket(interval time.Duration, id string) {
	s.buckets[interval] = append(s.buckets[interval], id)
}

func (s *Scheduler) removeFromBucket(interval time.Duration, id string) {
	ids := s.buckets[interval]
	for i, existingID := range ids {
		if existingID == id {
			// Delete preserving order not strictly necessary, swap-remove is faster
			s.buckets[interval] = append(ids[:i], ids[i+1:]...)
			break
		}
	}
	if len(s.buckets[interval]) == 0 {
		delete(s.buckets, interval)
		if t, ok := s.tickers[interval]; ok {
			t.Stop()
			delete(s.tickers, interval)
		}
	}
}

func (s *Scheduler) ensureTicker(interval time.Duration) {
	if _, exists := s.tickers[interval]; !exists && interval > 0 {
		ticker := time.NewTicker(interval)
		s.tickers[interval] = ticker
		
		go func(d time.Duration, t *time.Ticker) {
			for {
				select {
				case <-t.C:
					s.processBucket(d)
				case <-s.ctx.Done():
					t.Stop()
					return
				}
			}
		}(interval, ticker)
	}
}

func (s *Scheduler) processBucket(interval time.Duration) {
	s.mu.RLock()
	if s.locked {
		s.mu.RUnlock()
		s.logger.Debug().Msg("Skipping scheduled tick because scheduler is locked")
		return
	}
	ids, exists := s.buckets[interval]
	if !exists {
		s.mu.RUnlock()
		return
	}
	
	// Snapshot tasks to avoid holding lock while queuing
	tasksToQueue := make([]*ScheduledTask, 0, len(ids))
	for _, id := range ids {
		if task, ok := s.tasks[id]; ok {
			tasksToQueue = append(tasksToQueue, task)
		}
	}
	s.mu.RUnlock()

	for _, task := range tasksToQueue {
		select {
		case s.workQueue <- task:
		default:
			s.logger.Warn().Str("task_id", task.ID).Msg("Work queue full, skipping scheduled tick")
		}
	}
}

func (s *Scheduler) Stop() {
	s.cancel()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range s.tickers {
		t.Stop()
	}
}

func (s *Scheduler) GetStats() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return map[string]interface{}{
		"worker_count":     s.workerCount,
		"queue_depth":      len(s.workQueue),
		"bucket_count":     len(s.buckets),
		"task_count":       len(s.tasks),
		"scheduler_paused": s.paused,
		"scheduler_locked": s.locked,
	}
}
