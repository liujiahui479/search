package snapshotindex

import (
	"sync"
	"sync/atomic"
	"time"

	"git.in.zhihu.com/go/base/telemetry/statsd"
)

const defaultSnapshotInterval = 30 * time.Second

type DataFetcher[K comparable, V any] func() map[K]V

type SnapshotIndexData[K comparable, V any] struct {
	snapshot map[K]V

	dataFetcher DataFetcher[K, V]

	snapshotInterval time.Duration

	lastSnapshotTime atomic.Int64

	dirty atomic.Bool

	updating atomic.Bool

	initialized atomic.Bool

	initMu sync.Mutex
}

func NewSnapshotIndexData[K comparable, V any](dataFetcher DataFetcher[K, V], snapshotInterval time.Duration) *SnapshotIndexData[K, V] {
	if snapshotInterval <= 0 {
		snapshotInterval = defaultSnapshotInterval
	}

	s := &SnapshotIndexData[K, V]{
		dataFetcher:      dataFetcher,
		snapshotInterval: snapshotInterval,
	}

	return s
}

func (s *SnapshotIndexData[K, V]) Get() map[K]V {
	return s.refreshSnapshotIfNeeded()
}

func (s *SnapshotIndexData[K, V]) MarkDirty() {
	s.dirty.Store(true)
}

func (s *SnapshotIndexData[K, V]) refreshSnapshotIfNeeded() map[K]V {

	if !s.dirty.Load() {
		if snapshot := s.snapshot; snapshot != nil {
			return snapshot
		}
	}

	if s.initialized.Load() {
		s.tryAsyncRefresh()
		if snapshot := s.snapshot; snapshot != nil {
			return snapshot
		}
	}

	return s.syncInitSnapshot()
}

func (s *SnapshotIndexData[K, V]) syncInitSnapshot() map[K]V {
	s.initMu.Lock()
	defer s.initMu.Unlock()

	if s.initialized.Load() {
		if snapshot := s.snapshot; snapshot != nil {
			return snapshot
		}
	}

	statsd.Increment("maga.zhiplus.index.snapshot.refresh.snapshot.init.count")
	snapshot := s.doRefreshSnapshot()
	s.initialized.Store(true)
	return snapshot
}

func (s *SnapshotIndexData[K, V]) tryAsyncRefresh() {

	now := time.Now().UnixNano()
	lastUpdate := s.lastSnapshotTime.Load()
	if time.Duration(now-lastUpdate) < s.snapshotInterval {
		return
	}

	if !s.updating.CompareAndSwap(false, true) {
		return
	}

	go func() {
		defer s.updating.Store(false)
		statsd.Increment("maga.zhiplus.index.snapshot.refresh.snapshot.async.count")
		s.doRefreshSnapshot()
	}()
}

func (s *SnapshotIndexData[K, V]) doRefreshSnapshot() map[K]V {

	snapshot := s.dataFetcher()

	s.snapshot = snapshot
	s.lastSnapshotTime.Store(time.Now().UnixNano())
	s.dirty.Store(false)

	return snapshot
}

func (s *SnapshotIndexData[K, V]) ForceRefresh() map[K]V {
	return s.doRefreshSnapshot()
}
