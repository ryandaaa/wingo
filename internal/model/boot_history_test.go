package model

import (
	"fmt"
	"testing"
)

func bootXML(id, num int, data string) []byte {
	return []byte(fmt.Sprintf("<Event><System><Provider Name=%q/><EventID>%d</EventID><TimeCreated SystemTime=\"2027-01-01T00:00:00Z\"/><EventRecordID>%d</EventRecordID><Channel>%s</Channel></System><EventData>%s</EventData></Event>", BootLogProvider, id, num, BootLogChannel, data))
}
func TestBootHistoryActualFieldsAndUnknown(t *testing.T) {
	s, i, e := ParseBootEvent(bootXML(100, 1, "<Data Name=\"BootTime\">41234</Data><Data Name=\"MainPathBootTime\">15000</Data>"))
	if e != nil || i.Record != 0 || s.Total.MS != 41234 || s.Main.MS != 15000 || s.Post.Known {
		t.Fatal(s, i, e)
	}
	h := BootHistory{}
	h.Add(s, i)
	h.Add(s, i)
	for n, d := range []int{300, 1500, 700} {
		raw := bootXML(101, 2+n, fmt.Sprintf("<Data Name=\"Name\">example.exe</Data><Data Name=\"FriendlyName\">Example</Data><Data Name=\"DegradationTime\">%d</Data>", d))
		s, i, e := ParseBootEvent(raw)
		if e != nil {
			t.Fatal(e)
		}
		h.Add(s, i)
	}
	h.Sort()
	if len(h.Samples) != 1 || len(h.Impacts) != 1 || h.Impacts[0].Delay.MS != 1500 {
		t.Fatal(h)
	}
	if _, _, e := ParseBootEvent(bootXML(100, 7, "<Data Name=\"BootTime\">-1</Data>")); e == nil {
		t.Fatal("accepted invalid duration")
	}
}
