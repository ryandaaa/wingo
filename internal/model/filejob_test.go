package model

import (
	"errors"
	"sync"
	"testing"
)

func TestFileJobCleanOutcomes(t *testing.T) {
	j := NewFileJobTracker("copy", 2)
	j.Track([]string{"C:/folder/a", "C:/folder/b"})
	j.EnableTracking()
	j.Post("C:/folder/a/child", 0, true)
	if v := j.Snapshot(); v.Confirmed != 0 || v.OtherIssue {
		t.Fatal(v)
	}
	j.Post("c:/folder/A", 0, true)
	j.Post("C:/folder/b", 0, true)
	j.Progress(100, 40)
	j.FinishCallback(0)
	v := j.Complete(nil)
	if !v.AllConfirmed() || v.Confirmed != 2 || v.Unconfirmed != 0 || v.WorkDone != 40 {
		t.Fatal(v)
	}
	if j.RequestCancel() {
		t.Fatal("completed job canceled")
	}
}
func TestFileJobPartialAndUnknown(t *testing.T) {
	j := NewFileJobTracker("move", 3)
	j.Track([]string{"one", "two", "three"})
	j.EnableTracking()
	j.Post("one", 0, true)
	j.Post("two", 0x00270005, true)
	j.Post("three", 0x80004005, false)
	j.Post("one/child", 0x80004005, false)
	j.Progress(10, 11)
	if v := j.Snapshot(); v.WorkTotal != 0 || v.Confirmed != 1 || v.Failed != 1 || v.Skipped != 1 || v.Unconfirmed != 0 || !v.OtherIssue {
		t.Fatal(v)
	}
	j.FinishCallback(0)
	if v := j.Complete(nil); v.AllConfirmed() {
		t.Fatal("partial classified complete", v)
	}
	k := NewFileJobTracker("rename", 1)
	if k.RequestCancel() {
		t.Fatal("cancel before native tracking")
	}
	k.Track([]string{"a"})
	k.EnableTracking()
	k.Post("a", 0, false)
	k.FinishCallback(0)
	if v := k.Complete(nil); v.AllConfirmed() || v.Unconfirmed != 1 {
		t.Fatal(v)
	}
}
func TestFileJobCancellationAndRace(t *testing.T) {
	j := NewFileJobTracker("delete", 1)
	j.Track([]string{"a"})
	j.EnableTracking()
	var w sync.WaitGroup
	for i := 0; i < 32; i++ {
		w.Add(1)
		go func() { defer w.Done(); j.Snapshot(); j.Progress(10, 3); j.Post("a", 0, true); j.RequestCancel() }()
	}
	w.Wait()
	j.MarkAborted()
	j.FinishCallback(0x80004004)
	v := j.Complete(errors.New("Windows interrupted operation"))
	if !v.CancelRequested || !v.Aborted || v.AllConfirmed() || v.Confirmed != 1 {
		t.Fatal(v)
	}
}

func TestFileJobResolvedCollisionAndMerge(t *testing.T) {
	j := NewFileJobTracker("copy", 3)
	j.Track([]string{"a", "b", "c"})
	j.EnableTracking()
	j.Post("a", 0x0027000c, true)
	j.Post("b", 0x0027000e, true)
	j.Post("c", 0x00270006, true)
	j.FinishCallback(0)
	v := j.Complete(nil)
	if v.Confirmed != 2 || v.Unconfirmed != 1 || v.AllConfirmed() {
		t.Fatal(v)
	}
	j.Post("c", 0, true)
	if j.Snapshot() != v {
		t.Fatal("late event changed completed snapshot")
	}
}
