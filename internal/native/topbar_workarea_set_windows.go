//go:build windows

package native

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/ryandaaa/wingo/internal/model"
)

type topBarWorkLeaseSet struct{ Leases []topBarWorkLease }

func newTopBarWorkLeaseSet(expected []monitorChoice) topBarWorkLeaseSet {
	if len(expected) < 1 || len(expected) > 4 {
		return topBarWorkLeaseSet{}
	}
	actual, specs, e := readBrutalDisplayTopology(true)
	if e != nil || len(actual) != len(expected) {
		return topBarWorkLeaseSet{}
	}
	// One verified Explorer observation for the entire display set.
	trays, e := verifiedStockTrayRects()
	if e != nil {
		return topBarWorkLeaseSet{}
	}
	targets, e := model.PlanShellWorkAreaSet(specs, len(actual), trays)
	if e != nil {
		return topBarWorkLeaseSet{}
	}
	var set topBarWorkLeaseSet
	for _, target := range targets {
		var live, prior monitorChoice
		for _, m := range actual {
			if strings.EqualFold(m.Device, target.Monitor.Device) {
				live = m
				break
			}
		}
		for _, m := range expected {
			if strings.EqualFold(m.Device, target.Monitor.Device) {
				prior = m
				break
			}
		}
		if live.Handle == 0 || prior.Handle == 0 {
			return topBarWorkLeaseSet{}
		}
		lease := leaseFromPlan(live, target.Monitor.TopBarPixels, target.Area)
		if !lease.matchesInitial(prior) {
			return topBarWorkLeaseSet{}
		}
		set.Leases = append(set.Leases, lease)
	}
	if !set.valid() {
		return topBarWorkLeaseSet{}
	}
	return set
}
func (s topBarWorkLeaseSet) valid() bool {
	if len(s.Leases) < 1 || len(s.Leases) > 4 {
		return false
	}
	seen := map[string]bool{}
	for _, l := range s.Leases {
		key := strings.ToLower(l.Device)
		if !l.Valid || l.Handle == 0 || key == "" || seen[key] {
			return false
		}
		seen[key] = true
	}
	return true
}
func (s topBarWorkLeaseSet) fingerprint() string {
	if !s.valid() {
		return ""
	}
	values := make([]string, 0, len(s.Leases))
	for _, l := range s.Leases {
		values = append(values, l.fingerprint())
	}
	sort.Strings(values)
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(values, "\x00"))))
}
func (s topBarWorkLeaseSet) matches(alwaysVisible bool) bool {
	if !s.valid() {
		return false
	}
	for _, l := range s.Leases {
		if !l.matches(alwaysVisible) {
			return false
		}
	}
	return true
}
func (l topBarWorkLease) canApply() bool {
	m, e := monitorByDevice(l.Device)
	return l.Valid && e == nil && m.Handle == l.Handle && m.Info.Monitor == l.Monitor && monitorTopbarPixels(m.Handle) == l.TopBarPixels && (m.Info.Work == l.Original || m.Info.Work == l.Monitor || m.Info.Work == l.Base || m.Info.Work == l.Desired)
}
func (s topBarWorkLeaseSet) apply(alwaysVisible bool) bool {
	if !s.valid() || !stockShellAbsent() {
		return false
	}
	if len(s.Leases) == 1 {
		return s.Leases[0].apply(alwaysVisible)
	}
	// Recheck every monitor before the first SPI mutation. If any subsequent
	// mutation/readback fails, release every still-owned area to its original.
	for _, l := range s.Leases {
		if !l.canApply() {
			return false
		}
	}
	for _, l := range s.Leases {
		if !l.apply(alwaysVisible) {
			s.restore()
			return false
		}
	}
	if !s.matches(alwaysVisible) {
		s.restore()
		return false
	}
	return true
}
func (s topBarWorkLeaseSet) restore() {
	for _, l := range s.Leases {
		l.restore()
	}
}
func (s topBarWorkLeaseSet) verifyRestored() error {
	if !s.valid() {
		return errors.New("original display work areas unavailable")
	}
	if len(s.Leases) == 1 {
		return s.Leases[0].verifyRestored()
	}
	for until := time.Now().Add(3 * time.Second); time.Now().Before(until); {
		all := true
		for _, l := range s.Leases {
			m, e := monitorByDevice(l.Device)
			if e != nil || m.Handle != l.Handle || m.Info.Monitor != l.Monitor || monitorTopbarPixels(m.Handle) != l.TopBarPixels {
				return errors.New("display topology changed; original work areas cannot be verified")
			}
			if m.Info.Work != l.Original {
				all = false
			}
		}
		if all {
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	return errors.New("Windows returned, but not all original work areas were confirmed")
}
