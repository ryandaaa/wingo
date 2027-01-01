package model

import "testing"

func TestRunCompletionCycleAndRevision(t *testing.T) {
	c := NewRunPathCycle("C:\\U", 7, []string{"C:\\Users\\", "C:\\Uploads\\", "c:\\users\\", "C:\\U.txt", "bad\nname"})
	input := "C:\\U"
	for _, want := range []string{"C:\\U.txt", "C:\\Uploads\\", "C:\\Users\\", "C:\\U.txt"} {
		got, ok := c.Step(input, 7, 1)
		if !ok || got != want {
			t.Fatal(got, want, ok)
		}
		input = got
	}
	if got, ok := c.Step(input, 7, -1); !ok || got != "C:\\Users\\" {
		t.Fatal("reverse", got, ok)
	}
	if _, ok := c.Step("C:\\Users\\", 8, 1); ok {
		t.Fatal("edited request reused stale candidates")
	}
	if _, ok := c.Step("C:\\Other", 7, 1); ok {
		t.Fatal("changed text reused stale candidates")
	}
}
func TestRunCompletionEditRevision(t *testing.T) {
	s := New(t.TempDir())
	s.SetFocus("run")
	s.ReplaceText("C:\\U")
	first := s.RunRevision
	s.ReplaceText("s")
	s.Erase()
	if s.RunInput != "C:\\U" || s.RunRevision <= first {
		t.Fatal("retyped same path did not invalidate old async result")
	}
}

func TestRunCompletionQuotedNamesSortByPath(t *testing.T) {
	c := NewRunPathCycle("seed", 1, []string{`"C:\Alps docs\"`, `C:\alpha\`, `C:\alpine.txt`})
	current := "seed"
	for _, want := range []string{`C:\alpha\`, `C:\alpine.txt`, `"C:\Alps docs\"`} {
		got, ok := c.Step(current, 1, 1)
		if !ok || got != want {
			t.Fatal(got, want, ok)
		}
		current = got
	}
}
