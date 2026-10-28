package harvestschedule

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/robfig/cron/v3"
)

// CronRunner owns the process-local timers for persisted harvest schedules.
// The schedule definition remains in ScheduleStore; this component only
// restores enabled cron entries and delegates each tick to Service.Trigger.
type CronRunner struct {
	service *Service
	cron    *cron.Cron
	mu      sync.Mutex
	entries map[string]cron.EntryID
}

func NewCronRunner(service *Service) *CronRunner {
	return &CronRunner{
		service: service,
		cron:    cron.New(cron.WithSeconds()),
		entries: map[string]cron.EntryID{},
	}
}

// Start starts the timer loop. Call Service.Restore before Start so persisted
// schedules are registered before the first tick.
func (r *CronRunner) Start() {
	if r == nil || r.cron == nil {
		return
	}
	r.cron.Start()
}

func (r *CronRunner) Stop() {
	if r == nil || r.cron == nil {
		return
	}
	ctx := r.cron.Stop()
	<-ctx.Done()
}

// Sync replaces the timer for one schedule. Disabled/non-cron schedules are
// deliberately removed so toggling a plan cannot leave a stale runnable job.
func (r *CronRunner) Sync(item ScheduleItem) error {
	if r == nil || r.cron == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if existing, ok := r.entries[item.ID]; ok {
		r.cron.Remove(existing)
		delete(r.entries, item.ID)
	}
	if item.ID == "" || item.Mode != ModeCron || !item.Enabled {
		return nil
	}
	spec, err := normalizeQuartzCron(item.Cron)
	if err != nil {
		return fmt.Errorf("schedule %s: %w", item.ID, err)
	}
	entry, err := r.cron.AddFunc(spec, func() {
		if r.service != nil {
			_, _ = r.service.Trigger(context.Background(), item.ID)
		}
	})
	if err != nil {
		return fmt.Errorf("schedule %s: add cron: %w", item.ID, err)
	}
	r.entries[item.ID] = entry
	return nil
}

// normalizeQuartzCron accepts the six-field Quartz form used by the UI and
// translates the optional '?' wildcard to robfig/cron's '*'. Five-field cron
// expressions are accepted too and receive a zero seconds field.
func normalizeQuartzCron(expression string) (string, error) {
	fields := strings.Fields(strings.TrimSpace(expression))
	if len(fields) == 5 {
		fields = append([]string{"0"}, fields...)
	}
	if len(fields) != 6 {
		return "", fmt.Errorf("cron must contain five or six fields")
	}
	for i, field := range fields {
		if field == "?" {
			fields[i] = "*"
		}
	}
	return strings.Join(fields, " "), nil
}
