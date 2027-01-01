package model

import (
	"strings"
	"testing"
)

func TestEventIdentityAndFiltering(t *testing.T) {
	raw := []byte(`<Event xmlns="http://schemas.microsoft.com/win/2004/08/events/event"><System><Provider Name="Example"/><EventID>42</EventID><Level>2</Level><TimeCreated SystemTime="2027-01-01T00:00:00Z"/><EventRecordID>9</EventRecordID><Channel>System</Channel></System><EventData><Data Name="Status">Failed</Data></EventData></Event>`)
	d, e := ParseEventXML(raw)
	if e != nil || d.Record.EventID != 42 || d.Record.LevelName() != "Error" || len(d.Fields) != 1 {
		t.Fatal(d, e)
	}
	s := EventState{Channel: "System", Severity: "Errors", Query: "example 42"}
	if !s.Apply(EventSnapshot{Channel: "System", Events: []EventRecord{d.Record}}) || len(s.Filtered()) != 1 {
		t.Fatal(s)
	}
	s.Selected = d.Record.ActionID()
	if !s.ApplyDetail(d) || !strings.Contains(d.CopyText(), "Status: Failed") {
		t.Fatal("detail failed")
	}
	stale := d
	stale.Record.Provider = "Different"
	if s.ApplyDetail(stale) {
		t.Fatal("stale detail allowed")
	}
	if s.Apply(EventSnapshot{Channel: "Application"}) {
		t.Fatal("wrong channel accepted")
	}
	if _, e = ParseEventXML([]byte(strings.Replace(string(raw), "<Channel>System", "<Channel>Security", 1))); e == nil {
		t.Fatal("unsupported log accepted")
	}
	if _, e = ParseEventXML(make([]byte, MaxEventXML+1)); e == nil {
		t.Fatal("oversized event accepted")
	}
}

func TestEventCancellationStatus(t *testing.T) {
	s := EventState{Channel: "System", Loading: true, Status: "Canceling event read"}
	if !s.Apply(EventSnapshot{Channel: "System", Partial: true, Canceled: true}) || s.Loading || s.Status != "Event read canceled" {
		t.Fatalf("cancel state: %+v", s)
	}
	if !s.Apply(EventSnapshot{Channel: "System"}) || s.Status != "" {
		t.Fatalf("refresh state: %+v", s)
	}
}
