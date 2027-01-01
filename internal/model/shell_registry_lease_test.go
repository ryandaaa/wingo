package model

import (
	"errors"
	"reflect"
	"testing"
)

type recoveryStore struct {
	value, backup ShellRestartValue
	exists        bool
	fail          string
	log           []string
}

func (s *recoveryStore) FlushSetting() error {
	if s.fail == "flush" {
		return errors.New("flush failed")
	}
	return nil
}
func (s *recoveryStore) ReadSetting() (ShellRestartValue, error) { return s.value, nil }
func (s *recoveryStore) WriteSetting(v ShellRestartValue) error {
	s.log = append(s.log, "write")
	if s.fail == "write" {
		return errors.New("write failed")
	}
	s.value = v
	if s.fail == "write-after" {
		s.fail = ""
		return errors.New("write failed after commit")
	}
	return nil
}
func (s *recoveryStore) ReadBackup() (ShellRestartValue, bool, error) { return s.backup, s.exists, nil }
func (s *recoveryStore) SaveBackup(v ShellRestartValue) error {
	s.log = append(s.log, "backup")
	if s.fail == "backup" {
		return errors.New("backup failed")
	}
	s.backup = v
	s.exists = true
	return nil
}
func (s *recoveryStore) ClearBackup() error {
	s.log = append(s.log, "clear")
	if s.fail == "clear" {
		return errors.New("clear failed")
	}
	s.exists = false
	return nil
}
func TestShellRestartLeaseRestoreExact(t *testing.T) {
	for _, original := range []ShellRestartValue{{}, {true, 0}, {true, 1}, {true, 42}, {true, 0xffffffff}} {
		s := &recoveryStore{value: original}
		if e := BeginShellRestartLease(s); e != nil {
			t.Fatal(e)
		}
		if !s.exists || s.backup != original || s.value != ShellRestartDisabled || s.log[0] != "backup" {
			t.Fatal(s)
		}
		if e := RestoreShellRestartLease(s); e != nil {
			t.Fatal(e)
		}
		if s.exists || s.value != original {
			t.Fatal(s)
		}
		if e := RestoreShellRestartLease(s); e != nil {
			t.Fatal(e)
		}
	}
}
func TestShellRestartLeaseFailureSafety(t *testing.T) {
	original := ShellRestartValue{true, 1}
	for _, tc := range []struct {
		fail string
		log  []string
	}{
		{"backup", []string{"backup"}},
		{"write", []string{"backup", "write", "clear"}},
		{"write-after", []string{"backup", "write", "write", "clear"}},
	} {
		s := &recoveryStore{value: original, fail: tc.fail}
		if e := BeginShellRestartLease(s); e == nil {
			t.Fatal("accepted failure", tc.fail)
		}
		if s.value != original || !reflect.DeepEqual(s.log, tc.log) {
			t.Fatal(tc.fail, s)
		}
	}
	s := &recoveryStore{value: original}
	if e := BeginShellRestartLease(s); e != nil {
		t.Fatal(e)
	}
	if e := BeginShellRestartLease(s); e == nil {
		t.Fatal("overwrote pending backup")
	}
	s.fail = "write"
	if e := RestoreShellRestartLease(s); e == nil || !s.exists || s.value != ShellRestartDisabled {
		t.Fatal(s)
	}
	s.fail = "clear"
	if e := RestoreShellRestartLease(s); e == nil || !s.exists || s.value != original {
		t.Fatal(s)
	}
	s.fail = ""
	if e := RestoreShellRestartLease(s); e != nil || s.exists || s.value != original {
		t.Fatal(s)
	}
	s = &recoveryStore{value: original}
	if e := BeginShellRestartLease(s); e != nil {
		t.Fatal(e)
	}
	s.value = ShellRestartValue{true, 7}
	if e := RestoreShellRestartLease(s); e == nil || !s.exists || s.value.DWORD != 7 {
		t.Fatal(s)
	}
}
func TestShellRestartBackupEncoding(t *testing.T) {
	for _, v := range []ShellRestartValue{{}, {true, 0}, {true, 1}, {true, 0xffffffff}} {
		b := EncodeShellRestartBackup(v)
		got, e := DecodeShellRestartBackup(b)
		if e != nil || got != v {
			t.Fatal(v, got, e)
		}
	}
	for _, b := range [][]byte{nil, []byte("WGBR001"), []byte("WGBR001\x02\x00\x00\x00\x00"), []byte("WGBR001\x00\x01\x00\x00\x00")} {
		if _, e := DecodeShellRestartBackup(b); e == nil {
			t.Fatal("accepted invalid backup", b)
		}
	}
}
