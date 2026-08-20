package archive

import (
	"errors"
	"sort"
	"sync"
	"time"

	"example.com/backupmesh/internal/model"
)

var (
	ErrPromotionConflict = errors.New("archive: promotion conflict")
	ErrUnknownTier       = errors.New("archive: unknown tier")
	ErrMissingSource     = errors.New("archive: chunk has no source tier record")
)

const (
	TierHot  = "hot"
	TierCold = "cold"
)

// TierStore tracks which snapshot chunks live on which archive tier.
type TierStore struct {
	mu    sync.Mutex
	tiers map[string]string
}

func NewTierStore() *TierStore {
	return &TierStore{tiers: make(map[string]string)}
}

func (s *TierStore) Tier(chunkDigest string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tier, exists := s.tiers[chunkDigest]
	return tier, exists
}

// Track registers a freshly staged chunk on the hot tier so promotion always
// has a source record to copy from.
func (s *TierStore) Track(chunkDigest string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.tiers[chunkDigest]; !exists {
		s.tiers[chunkDigest] = TierHot
	}
}

// Promote moves a chunk from the hot tier to the cold tier. Promotion is an
// all-or-nothing action: the source tier record must already exist before the
// tier is changed. A missing source record is surfaced as ErrMissingSource and
// leaves the tier untouched, so callers never observe a cold tier without a
// real backing file.
func (s *TierStore) Promote(chunkDigest string, snapshot model.Snapshot, current model.Snapshot, currentExists bool, now time.Time) error {
	if snapshot.Generation != current.Generation && currentExists {
		return ErrPromotionConflict
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	tier, exists := s.tiers[chunkDigest]
	if !exists {
		return ErrMissingSource
	}
	if tier == TierHot {
		s.tiers[chunkDigest] = TierCold
	}
	return nil
}

// TrackIfMissing registers a chunk as hot unless it is already tracked.
func (s *TierStore) TrackIfMissing(chunkDigest string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.tiers[chunkDigest]; !exists {
		s.tiers[chunkDigest] = TierHot
	}
}

func (s *TierStore) Demote(chunkDigest string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.tiers[chunkDigest]; !exists {
		return ErrUnknownTier
	}
	s.tiers[chunkDigest] = TierHot
	return nil
}

func (s *TierStore) Snapshot() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make([]string, 0, len(s.tiers))
	for digest, tier := range s.tiers {
		if tier == TierCold {
			result = append(result, digest)
		}
	}
	sort.Strings(result)
	return result
}
