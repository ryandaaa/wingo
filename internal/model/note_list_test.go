package model

import (
	"reflect"
	"testing"
	"unicode/utf16"
)

func TestNoteListSelectedLines(t *testing.T) {
	units := utf16.Encode([]rune("Heading\rPekanbaru\rSamarinda\vJakarta\rPadang\rOutside"))
	plan := PlanNoteList(units, 8, 41)
	if plan.Start != 8 || plan.End != 42 || !reflect.DeepEqual(plan.SoftBreaks, []int32{27}) || !reflect.DeepEqual(plan.ParagraphMarks, []int32{17, 27, 35, 42}) {
		t.Fatalf("%+v", plan)
	}
	partial := PlanNoteList(utf16.Encode([]rune("a\vb\vc")), 2, 3)
	if !reflect.DeepEqual(partial.SoftBreaks, []int32{1, 3}) || partial.Start != 2 || partial.End != 3 {
		t.Fatal(partial)
	}
	caret := PlanNoteList(utf16.Encode([]rune("a\vb\vc")), 2, 2)
	if len(caret.SoftBreaks) != 0 {
		t.Fatal(caret)
	}
}
