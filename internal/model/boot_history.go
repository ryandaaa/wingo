package model

import (
	"encoding/xml"
	"errors"
	"sort"
	"strconv"
	"strings"
	"time"
)

const BootLogChannel = "Microsoft-Windows-Diagnostics-Performance/Operational"
const BootLogProvider = "Microsoft-Windows-Diagnostics-Performance"

type BootDuration struct {
	MS    uint32
	Known bool
}
type BootSample struct {
	Time              time.Time
	Record            uint64
	Total, Main, Post BootDuration
}
type BootImpact struct {
	Name, Friendly string
	Time           time.Time
	Record         uint64
	EventID        uint32
	Delay          BootDuration
}
type BootHistory struct {
	Samples                           []BootSample
	Impacts                           []BootImpact
	Error                             string
	Partial, Loading, CancelRequested bool
	Progress                          int
}

func bootDuration(s string) BootDuration {
	n, e := strconv.ParseUint(strings.TrimSpace(s), 10, 32)
	if e != nil {
		return BootDuration{}
	}
	return BootDuration{MS: uint32(n), Known: true}
}

// Only known local Windows performance records are accepted. Missing values
// remain unknown rather than being presented as zero seconds. No event fields
// are used as commands or paths to open.
func ParseBootEvent(raw []byte) (BootSample, BootImpact, error) {
	if len(raw) == 0 || len(raw) > MaxEventXML {
		return BootSample{}, BootImpact{}, errors.New("Boot event exceeds XML limit")
	}
	var v eventXML
	if e := xml.Unmarshal(raw, &v); e != nil {
		return BootSample{}, BootImpact{}, e
	}
	a := v.System
	t, e := time.Parse(time.RFC3339Nano, a.TimeCreated.SystemTime)
	if e != nil || a.Channel != BootLogChannel || a.Provider.Name != BootLogProvider || a.RecordID == 0 {
		return BootSample{}, BootImpact{}, errors.New("Invalid boot event identity")
	}
	fields := map[string]string{}
	for _, p := range v.Data.Items {
		switch p.Name {
		case "BootTime", "MainPathBootTime", "BootPostBootTime", "Name", "FriendlyName", "DegradationTime":
			if _, ok := fields[p.Name]; ok {
				return BootSample{}, BootImpact{}, errors.New("Duplicate boot event field")
			}
			fields[p.Name] = clampEventText(p.Text, 1024)
		}
	}
	switch a.EventID {
	case 100:
		s := BootSample{Time: t, Record: a.RecordID, Total: bootDuration(fields["BootTime"]), Main: bootDuration(fields["MainPathBootTime"]), Post: bootDuration(fields["BootPostBootTime"])}
		if !s.Total.Known && !s.Main.Known && !s.Post.Known {
			return BootSample{}, BootImpact{}, errors.New("Boot durations unavailable")
		}
		return s, BootImpact{}, nil
	case 101, 103:
		i := BootImpact{Name: fields["Name"], Friendly: fields["FriendlyName"], Time: t, Record: a.RecordID, EventID: a.EventID, Delay: bootDuration(fields["DegradationTime"])}
		if i.Name == "" || !i.Delay.Known {
			return BootSample{}, BootImpact{}, errors.New("Startup slowdown unavailable")
		}
		return BootSample{}, i, nil
	default:
		return BootSample{}, BootImpact{}, errors.New("Unsupported diagnostics event")
	}
}
func (h *BootHistory) Add(s BootSample, i BootImpact) {
	if s.Record != 0 {
		for _, v := range h.Samples {
			if v.Record == s.Record {
				return
			}
		}
		h.Samples = append(h.Samples, s)
	}
	if i.Record != 0 {
		key := strings.ToLower(i.Name)
		for n, v := range h.Impacts {
			if strings.ToLower(v.Name) == key {
				if i.Delay.MS > v.Delay.MS {
					h.Impacts[n] = i
				}
				return
			}
		}
		h.Impacts = append(h.Impacts, i)
	}
}
func (h *BootHistory) Sort() {
	sort.SliceStable(h.Samples, func(i, j int) bool { return h.Samples[i].Time.After(h.Samples[j].Time) })
	sort.SliceStable(h.Impacts, func(i, j int) bool { return h.Impacts[i].Delay.MS > h.Impacts[j].Delay.MS })
}
