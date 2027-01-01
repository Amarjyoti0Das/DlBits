package app

import (
	"slices"
	"sync"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

type PowerService struct {
	mu                 sync.RWMutex
	rules              []core.RoutingRule
	schedules          []core.BandwidthSchedule
	hooks              []core.HookConfig
	rulesLoaded        bool
	schedulesLoaded    bool
	hooksLoaded        bool
	lastScheduledLimit int64
	scheduledActive    bool
}

func (p *PowerService) scheduleState() (active bool, lastLimit int64) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.scheduledActive, p.lastScheduledLimit
}

func (p *PowerService) setScheduleState(active bool, lastLimit int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.scheduledActive = active
	p.lastScheduledLimit = lastLimit
}

func loadPowerItems[T any](p *PowerService, store StorageBackend, loaded *bool, dst *[]T, load func(powerFeatureStore) ([]T, error)) []T {
	p.mu.RLock()
	if *loaded {
		out := slices.Clone(*dst)
		p.mu.RUnlock()
		return out
	}
	p.mu.RUnlock()

	var items []T
	loadErr := false
	if ps, ok := store.(powerFeatureStore); ok {
		got, err := load(ps)
		if err != nil {
			loadErr = true
		} else {
			items = got
		}
	}
	p.mu.Lock()
	if !*loaded && !loadErr {
		if items == nil {
			items = []T{}
		}
		*dst = items
		*loaded = true
	}
	out := slices.Clone(*dst)
	if out == nil {
		out = []T{}
	}
	p.mu.Unlock()
	return out
}

func savePowerItems[T any](p *PowerService, store StorageBackend, items []T, validate func(T) error, save func(powerFeatureStore, []T) error, loaded *bool, dst *[]T) error {
	for _, item := range items {
		if err := validate(item); err != nil {
			return err
		}
	}
	cloned := slices.Clone(items)
	if cloned == nil {
		cloned = []T{}
	}
	if ps, ok := store.(powerFeatureStore); ok {
		if err := save(ps, cloned); err != nil {
			return err
		}
	}
	p.mu.Lock()
	*dst = cloned
	*loaded = true
	p.mu.Unlock()
	return nil
}
