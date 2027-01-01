package model

import (
	"errors"
	"testing"
)

type fakeTouchpadStore struct {
	v, backup          TouchpadThreeSettings
	present            bool
	writes             int
	failWrite          int
	failSave           bool
	wroteWithoutBackup bool
}

func (f *fakeTouchpadStore) ReadValue(i int) (TouchpadDWORD, error) { return f.v[i], nil }
func (f *fakeTouchpadStore) WriteValue(i int, v TouchpadDWORD) error {
	if !f.present {
		f.wroteWithoutBackup = true
	}
	f.writes++
	if f.failWrite == f.writes {
		return errors.New("simulated write failure")
	}
	f.v[i] = v
	return nil
}
func (f *fakeTouchpadStore) FlushValues() error { return nil }
func (f *fakeTouchpadStore) Backup() (TouchpadThreeSettings, bool, error) {
	return f.backup, f.present, nil
}
func (f *fakeTouchpadStore) SaveBackup(v TouchpadThreeSettings) error {
	if f.failSave || f.present {
		return errors.New("backup failure")
	}
	f.backup, f.present = v, true
	return nil
}
func (f *fakeTouchpadStore) ClearBackup() error { f.present = false; return nil }

func TestTouchpadLeasePreservesMissingValueAndRestores(t *testing.T) {
	old := TouchpadThreeSettings{{true, 1}, {}, {true, 2}, {true, 1}, {}}
	f := &fakeTouchpadStore{v: old}
	b := EncodeTouchpadThreeBackup(old)
	if got, e := DecodeTouchpadThreeBackup(b); e != nil || got != old {
		t.Fatal(got, e)
	}
	b[8+5+1] = 1
	if _, e := DecodeTouchpadThreeBackup(b); e == nil {
		t.Fatal("malformed absent value accepted")
	}
	if e := BeginTouchpadThreeLease(f, old); e != nil || !f.present || f.v != ThreeGestureDisabledSettings() || f.wroteWithoutBackup {
		t.Fatal(f, e)
	}
	if e := BeginTouchpadThreeLease(f, old); e == nil {
		t.Fatal("overwrote pending backup")
	}
	o, e := RestoreTouchpadThreeLease(f, func() error { return nil })
	if e != nil || !o.HadBackup || o.ExternalMask != 0 || f.present || f.v != old {
		t.Fatal(f, o, e)
	}
	if o, e := RestoreTouchpadThreeLease(f, func() error { return nil }); e != nil || o.HadBackup {
		t.Fatal(o, e)
	}
}
func TestTouchpadLeaseCrashAtEachWrite(t *testing.T) {
	old := TouchpadThreeSettings{{true, 1}, {}, {true, 2}, {true, 1}, {true, 3}}
	target := ThreeGestureDisabledSettings()
	order := []int{1, 2, 3, 4, 0}
	for n := 0; n <= 5; n++ {
		f := &fakeTouchpadStore{v: old, backup: old, present: true}
		for _, i := range order[:n] {
			f.v[i] = target[i]
		}
		o, e := RestoreTouchpadThreeLease(f, func() error { return nil })
		if e != nil || !o.HadBackup || f.present || f.v != old {
			t.Fatal(n, f, o, e)
		}
	}
	for n := 1; n <= 5; n++ {
		f := &fakeTouchpadStore{v: old, failWrite: n}
		if e := BeginTouchpadThreeLease(f, old); e == nil || !f.present || f.v != old || f.wroteWithoutBackup {
			t.Fatal(n, f, e)
		}
	}
	f := &fakeTouchpadStore{v: old, failSave: true}
	if e := BeginTouchpadThreeLease(f, old); e == nil || f.writes != 0 {
		t.Fatal(f, e)
	}
}
func TestTouchpadLeasePreservesExternalChanges(t *testing.T) {
	old := TouchpadThreeSettings{{true, 1}, {true, 1}, {true, 2}, {true, 1}, {true, 3}}
	f := &fakeTouchpadStore{v: old}
	if e := BeginTouchpadThreeLease(f, old); e != nil {
		t.Fatal(e)
	}
	external := TouchpadDWORD{true, 19}
	f.v[3] = external
	o, e := RestoreTouchpadThreeLease(f, func() error { return nil })
	old[3] = external
	if e != nil || o.ExternalMask != 1<<3 || f.v != old || f.present {
		t.Fatal(f, o, e)
	}
}

func TestTouchpadLeaseKeepsJournalUntilCacheVerified(t *testing.T) {
	old := TouchpadThreeSettings{{true, 1}, {}, {true, 2}, {true, 1}, {true, 3}}
	f := &fakeTouchpadStore{v: old}
	if e := BeginTouchpadThreeLease(f, old); e != nil {
		t.Fatal(e)
	}
	if o, e := RestoreTouchpadThreeLease(f, func() error { return errors.New("Explorer missing") }); e == nil || !o.HadBackup || !f.present || f.v != old {
		t.Fatal("cache failure lost journal or registry recovery", f, o, e)
	}
	if e := BeginTouchpadThreeLease(f, old); e == nil {
		t.Fatal("new lease while cache recovery pending")
	}
	if o, e := RestoreTouchpadThreeLease(f, nil); e == nil || !o.HadBackup || !f.present {
		t.Fatal("missing verifier cleared journal", f, o, e)
	}
	if o, e := RestoreTouchpadThreeLease(f, func() error {
		f.v[1] = TouchpadDWORD{true, 19}
		return nil
	}); e == nil || !o.HadBackup || !f.present {
		t.Fatal("concurrent change cleared journal", f, o, e)
	}
	if o, e := RestoreTouchpadThreeLease(f, func() error { return nil }); e != nil || f.present || o.ExternalMask != 1<<1 || f.v[1].Value != 19 {
		t.Fatal("repeated recovery failed or lost external settings", f, o, e)
	}
}

func TestTouchpadRegistryPhaseKeepsJournal(t *testing.T) {
	old := TouchpadThreeSettings{{true, 1}, {}, {true, 2}, {true, 1}, {true, 3}}
	f := &fakeTouchpadStore{v: old}
	if e := BeginTouchpadThreeLease(f, old); e != nil {
		t.Fatal(e)
	}
	if o, e := RestoreTouchpadThreeRegistry(f); e != nil || !o.HadBackup || f.v != old || !f.present {
		t.Fatal(f, o, e)
	}
	if o, e := RestoreTouchpadThreeLease(f, func() error { return nil }); e != nil || !o.HadBackup || f.present {
		t.Fatal("second phase", f, o, e)
	}
}
