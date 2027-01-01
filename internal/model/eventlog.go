package model

import (
	"encoding/xml"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

const MaxEventXML = 256 << 10
const MaxEventRecords = 256

type EventRecord struct {
	Channel, Provider string
	RecordID          uint64
	EventID           uint32
	Level             uint8
	Time              time.Time
}

func (e EventRecord) ActionID() string { return fmt.Sprintf("%s/%d", e.Channel, e.RecordID) }
func (e EventRecord) Equal(other EventRecord) bool {
	return e.Channel == other.Channel && e.RecordID == other.RecordID && e.EventID == other.EventID && e.Provider == other.Provider && e.Time.Equal(other.Time)
}
func (e EventRecord) LevelName() string {
	switch e.Level {
	case 0:
		return "Always"
	case 1:
		return "Critical"
	case 2:
		return "Error"
	case 3:
		return "Warning"
	case 4:
		return "Information"
	case 5:
		return "Verbose"
	default:
		return fmt.Sprintf("Level %d", e.Level)
	}
}
func ValidEventChannel(v string) bool { return v == "System" || v == "Application" }

type EventField struct{ Name, Value string }
type EventDetail struct {
	Record         EventRecord
	Message, Error string
	Fields         []EventField
	Partial        bool
}
type EventSnapshot struct {
	Channel  string
	Events   []EventRecord
	Error    string
	Partial  bool
	Canceled bool
}
type EventState struct {
	Snapshot                                   EventSnapshot
	Channel, Query, Severity, Selected, Status string
	Detail                                     EventDetail
	Loading, DetailLoading                     bool
	Progress, Scroll, DetailScroll             int
}
type eventXML struct {
	XMLName xml.Name `xml:"Event"`
	System  struct {
		Provider struct {
			Name string `xml:"Name,attr"`
		} `xml:"Provider"`
		EventID     uint32 `xml:"EventID"`
		Level       uint8  `xml:"Level"`
		TimeCreated struct {
			SystemTime string `xml:"SystemTime,attr"`
		} `xml:"TimeCreated"`
		RecordID uint64 `xml:"EventRecordID"`
		Channel  string `xml:"Channel"`
	} `xml:"System"`
	Data struct {
		Items []struct {
			Name string `xml:"Name,attr"`
			Text string `xml:",chardata"`
		} `xml:"Data"`
	} `xml:"EventData"`
	Rendering struct {
		Message string `xml:"Message"`
	} `xml:"RenderingInfo"`
}

func clampEventText(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	if len(s) > maxLen {
		r := []rune(s)
		if len(r) > maxLen/2 {
			r = r[:maxLen/2]
		}
		s = string(r)
	}
	return s
}
func ParseEventXML(raw []byte) (EventDetail, error) {
	var out EventDetail
	if len(raw) == 0 || len(raw) > MaxEventXML {
		return out, errors.New("Event XML exceeds the display limit")
	}
	var v eventXML
	if e := xml.Unmarshal(raw, &v); e != nil {
		return out, e
	}
	t, e := time.Parse(time.RFC3339Nano, v.System.TimeCreated.SystemTime)
	if e != nil {
		return out, e
	}
	a := v.System
	if !ValidEventChannel(a.Channel) || a.RecordID == 0 || a.Provider.Name == "" || len(a.Provider.Name) > 1024 {
		return out, errors.New("Invalid or unsupported event identity")
	}
	out.Record = EventRecord{Channel: a.Channel, Provider: a.Provider.Name, RecordID: a.RecordID, EventID: a.EventID, Level: a.Level, Time: t}
	out.Message = clampEventText(v.Rendering.Message, 16000)
	for i, p := range v.Data.Items {
		if i >= 24 {
			out.Partial = true
			break
		}
		name := clampEventText(p.Name, 256)
		if name == "" {
			name = fmt.Sprintf("Data %d", i+1)
		}
		value := clampEventText(p.Text, 2048)
		if len(p.Text) > len(value) {
			out.Partial = true
		}
		if value != "" {
			out.Fields = append(out.Fields, EventField{name, value})
		}
	}
	return out, nil
}
func (s EventState) Filtered() []EventRecord {
	q := strings.Fields(strings.ToLower(s.Query))
	var out []EventRecord
	for _, e := range s.Snapshot.Events {
		if s.Channel != "" && e.Channel != s.Channel {
			continue
		}
		if s.Severity == "Errors" && e.Level != 1 && e.Level != 2 || s.Severity == "Warnings" && e.Level != 3 {
			continue
		}
		v := strings.ToLower(e.Provider + " " + e.LevelName() + " " + fmt.Sprint(e.EventID) + " " + fmt.Sprint(e.RecordID))
		ok := true
		for _, t := range q {
			if !strings.Contains(v, t) {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, e)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Time.After(out[j].Time) || out[i].Time.Equal(out[j].Time) && out[i].RecordID > out[j].RecordID
	})
	return out
}
func (s EventState) SelectedRecord() (EventRecord, bool) {
	for _, e := range s.Filtered() {
		if e.ActionID() == s.Selected {
			return e, true
		}
	}
	return EventRecord{}, false
}
func (s *EventState) Apply(v EventSnapshot) bool {
	if v.Channel != s.Channel {
		return false
	}
	s.Snapshot = v
	s.Loading = false
	s.Status = ""
	s.Progress = len(v.Events)
	if v.Canceled {
		s.Status = "Event read canceled"
	}
	if _, ok := s.SelectedRecord(); !ok {
		s.Selected = ""
		s.Detail = EventDetail{}
	}
	return true
}
func (s *EventState) ApplyDetail(v EventDetail) bool {
	e, ok := s.SelectedRecord()
	if !ok || !v.Record.Equal(e) {
		return false
	}
	s.Detail = v
	s.DetailLoading = false
	return true
}
func (d EventDetail) CopyText() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\nEvent %d\nRecord %d\n%s\n%s\n", d.Record.Provider, d.Record.EventID, d.Record.RecordID, d.Record.Channel, d.Record.Time.Local().Format(time.RFC3339))
	if d.Message != "" {
		b.WriteString(d.Message)
		b.WriteByte('\n')
	}
	for _, v := range d.Fields {
		fmt.Fprintf(&b, "%s: %s\n", v.Name, v.Value)
	}
	return b.String()
}
