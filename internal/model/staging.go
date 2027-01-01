package model

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

// StagingProtocol is the explicit compatibility boundary between a pinned
// supervisor/watchdog and replaceable, ordinary-user shell surfaces.
const StagingProtocol = 1
const StagingHandoffTimeout = 20 * time.Second

type StagingMessage struct {
	Generation uint32 `json:"generation"`
	Phase      string `json:"phase"`
	SHA256     string `json:"sha256"`
	Surfaces   string `json:"surfaces,omitempty"`
}

func StagingExeName(hash string) (string, error) {
	if len(hash) != 64 || strings.ToLower(hash) != hash {
		return "", errors.New("invalid update SHA256")
	}
	if _, e := hex.DecodeString(hash); e != nil {
		return "", e
	}
	return "WinGo-stage-" + hash[:16] + ".exe", nil
}
func (m StagingMessage) Validate(generation uint32, phase string) error {
	if generation == 0 || m.Generation != generation || m.Phase != phase {
		return errors.New("stale or unexpected staging generation")
	}
	if _, e := StagingExeName(m.SHA256); e != nil {
		return e
	}
	if phase == "launched" {
		refs, e := ParseShellSurfaces(m.Surfaces)
		if e != nil || len(refs) != 2 {
			return errors.New("staging requires exact single-display surface pair")
		}
	} else if m.Surfaces != "" {
		return errors.New("unexpected surface identities")
	}
	return nil
}

// A watcher permits an expected surface exit only after independently
// acknowledging the next generation. The deadline is never extended by
// subsequent messages and does not relax supervisor, stop or recovery checks.
type StagingHandoff struct {
	Generation uint32
	Hash       string
	Deadline   time.Time
}

func (h *StagingHandoff) Prepare(now time.Time, current uint32, m StagingMessage) error {
	if h.Generation != 0 || current == ^uint32(0) {
		return errors.New("handoff already active or overflow")
	}
	if e := m.Validate(current+1, "prepare"); e != nil {
		return e
	}
	h.Generation = m.Generation
	h.Hash = m.SHA256
	h.Deadline = now.Add(StagingHandoffTimeout)
	return nil
}
func (h StagingHandoff) Active() bool               { return h.Generation != 0 }
func (h StagingHandoff) Expired(now time.Time) bool { return h.Active() && !now.Before(h.Deadline) }
func (h *StagingHandoff) Commit(now time.Time, m StagingMessage, oldGone, newAlive bool) error {
	if !h.Active() || h.Expired(now) || !oldGone || !newAlive {
		return errors.New("unverified staging handoff")
	}
	if e := m.Validate(h.Generation, "launched"); e != nil {
		return e
	}
	if m.SHA256 != h.Hash {
		return fmt.Errorf("staging executable changed")
	}
	*h = StagingHandoff{}
	return nil
}
