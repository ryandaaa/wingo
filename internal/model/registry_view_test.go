package model

import (
	"encoding/binary"
	"strings"
	"testing"
)

func TestRegistryLocationAndValueIdentity(t *testing.T) {
	v, e := ParseRegistryLocation("HKEY_CURRENT_USER\\Software\\Example")
	if e != nil || v.String() != "HKCU\\Software\\Example" || v.Parent().String() != "HKCU\\Software" {
		t.Fatal(v, e)
	}
	for _, bad := range []string{"\\\\remote\\HKCU", "HKCU\\..", "HKCU\\\\bad", "unknown\\foo", "HKCU\\\x00"} {
		if _, e = ParseRegistryLocation(bad); e == nil {
			t.Fatal("accepted", bad)
		}
	}
	s := RegistryState{}
	s.Init()
	if !s.Navigate(v.String()) || !s.NavigateBack() || s.Key != "HKCU" || !s.NavigateForward() || s.Key != v.String() {
		t.Fatal(s)
	}
	m := RegistryValueMeta{ID: RegistryValueID(s.Key, "Example"), Name: "Example", Known: true, Kind: 4, Size: 4}
	if !s.Apply(RegistrySnapshot{Key: s.Key, Values: []RegistryValueMeta{m}}) {
		t.Fatal("snapshot rejected")
	}
	s.Selected = m.ID
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], 42)
	d, e := DecodeRegistryValue(m, s.Key, b[:])
	if e != nil || !strings.Contains(d.Text, "42") || !s.ApplyDetail(d) {
		t.Fatal(d, e)
	}
	d.Key = "HKLM"
	if s.ApplyDetail(d) {
		t.Fatal("accepted stale detail")
	}
	if _, e = DecodeRegistryValue(m, s.Key, b[:2]); e == nil {
		t.Fatal("size change accepted")
	}
	s.Navigate("HKLM")
	if s.Detail.Text != "" || s.Selected != "" {
		t.Fatal("detail retained across key")
	}
}
