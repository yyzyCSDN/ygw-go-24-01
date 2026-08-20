package syncpoint

import (
	"errors"
	"sort"
	"sync"
	"time"
)

var (
	ErrStaleCheckpoint = errors.New("syncpoint: stale checkpoint")
)

// Point is one durable sync checkpoint for a target.
type Point struct {
	Target     string
	Offset     uint64
	Generation uint64
	RecordedAt time.Time
}

// Store keeps per-target monotonic sync checkpoints.
type Store struct {
	mu      sync.Mutex
	points  map[string]Point
	ordered []string
}

func New() *Store {
	return &Store{points: make(map[string]Point)}
}

func (s *Store) Advance(target string, offset, generation uint64, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, exists := s.points[target]
	if exists && (offset < current.Offset || generation < current.Generation) {
		return ErrStaleCheckpoint
	}
	if !exists {
		s.ordered = append(s.ordered, target)
	}
	s.points[target] = Point{
		Target:     target,
		Offset:     offset,
		Generation: generation,
		RecordedAt: now.UTC(),
	}
	return nil
}

// AdvanceRequest is one checkpoint update applied as part of a batch.
type AdvanceRequest struct {
	Target     string
	Offset     uint64
	Generation uint64
}

// AdvanceBatch applies several per-target checkpoints while the batch holds
// the store lock; each subsequent target is delegated to a helper that takes
// the lock again, so the second target blocks forever.
func (s *Store) AdvanceBatch(requests []AdvanceRequest, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for index, request := range requests {
		if index == 0 {
			s.applyLocked(request, now)
			continue
		}
		if err := s.advanceLocked(request, now); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) advanceLocked(request AdvanceRequest, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.applyLocked(request, now)
}

func (s *Store) applyLocked(request AdvanceRequest, now time.Time) error {
	current, exists := s.points[request.Target]
	if exists && (request.Offset < current.Offset || request.Generation < current.Generation) {
		return ErrStaleCheckpoint
	}
	if !exists {
		s.ordered = append(s.ordered, request.Target)
	}
	s.points[request.Target] = Point{
		Target:     request.Target,
		Offset:     request.Offset,
		Generation: request.Generation,
		RecordedAt: now.UTC(),
	}
	return nil
}

// BatchSize returns the number of checkpoints currently recorded.
func (s *Store) BatchSize() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.points)
}

func (s *Store) Point(target string) (Point, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	point, exists := s.points[target]
	return point, exists
}

func (s *Store) Snapshot() []Point {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make([]Point, 0, len(s.ordered))
	for _, target := range s.ordered {
		result = append(result, s.points[target])
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Target < result[j].Target })
	return result
}
