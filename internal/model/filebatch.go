package model

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func (e *Explorer) ClipboardPaths() []string {
	if len(e.BatchClipboard) > 0 {
		return append([]string(nil), e.BatchClipboard...)
	}
	if e.Clipboard.Path != "" {
		return []string{e.Clipboard.Path}
	}
	return nil
}
func (e *Explorer) checkedSelection() ([]string, error) {
	paths := e.SelectedPaths()
	if len(paths) == 0 || len(paths) > 128 {
		return nil, errors.New("select 1–128 items")
	}
	result := make([]string, 0, len(paths))
	seen := map[string]bool{}
	for _, x := range paths {
		p, err := e.checked(x)
		if err != nil {
			return nil, err
		}
		if p == e.Root {
			return nil, errors.New("cannot operate on preview root")
		}
		k := strings.ToLower(p)
		if seen[k] {
			continue
		}
		seen[k] = true
		result = append(result, p)
	}
	for i, p := range result {
		for j, q := range result {
			if i != j && Inside(p, q) {
				return nil, errors.New("nested selection is not supported")
			}
		}
	}
	return result, nil
}
func (e *Explorer) copyBatch(cut bool) error {
	paths, err := e.checkedSelection()
	if err != nil {
		return err
	}
	e.BatchClipboard = paths
	e.Clipboard = FileClipboard{paths[0], cut}
	return nil
}

// Batch moves must preflight both destinations and the original sources before
// any mutation. Unexpected failures attempt reverse rollback of completed moves.
func moveBatch(plan []FileMove) error {
	completed := make([]FileMove, 0, len(plan))
	for _, m := range plan {
		var err error
		if _, stat := os.Lstat(m.To); !os.IsNotExist(stat) {
			err = errors.New("destination changed")
		} else {
			err = os.Rename(m.From, m.To)
		}
		if err != nil {
			for i := len(completed) - 1; i >= 0; i-- {
				v := completed[i]
				if rollback := os.Rename(v.To, v.From); rollback != nil {
					return fmt.Errorf("move failed: %v; rollback also failed: %w", err, rollback)
				}
			}
			return err
		}
		completed = append(completed, m)
	}
	return nil
}
func reverseMoves(plan []FileMove) []FileMove {
	out := make([]FileMove, len(plan))
	for i, p := range plan {
		out[i] = FileMove{p.To, p.From}
	}
	return out
}
func (e *Explorer) recordUndo(m []FileMove) {
	if len(m) > 0 {
		e.Undo = append(e.Undo, m...)
		e.UndoGroups = append(e.UndoGroups, len(m))
	}
}
func (e *Explorer) pasteBatch() error {
	if e.ReadOnly {
		return errors.New("read-only preview")
	}
	paths := e.ClipboardPaths()
	parent := e.Tab().Current.Path
	if parent == "" {
		return errors.New("open a folder first")
	}
	var plan []FileMove
	seen := map[string]bool{}
	for _, x := range paths {
		p, err := e.checked(x)
		if err != nil {
			return err
		}
		dst, err := e.destination(parent, filepath.Base(p))
		if err != nil {
			return err
		}
		if Inside(p, dst) {
			return errors.New("cannot paste folder into itself")
		}
		key := strings.ToLower(dst)
		if seen[key] {
			return errors.New("duplicate destination name")
		}
		seen[key] = true
		plan = append(plan, FileMove{p, dst})
	}
	if e.Clipboard.Cut {
		if err := moveBatch(plan); err != nil {
			return err
		}
		e.recordUndo(reverseMoves(plan))
		e.BatchClipboard = nil
		e.Clipboard = FileClipboard{}
	} else {
		tmp, err := os.MkdirTemp(parent, ".wingo-batch-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(tmp)
		staged := make([]FileMove, 0, len(plan))
		for i, p := range plan {
			src := filepath.Join(tmp, fmt.Sprint(i))
			if err = copyTree(p.From, src); err != nil {
				return err
			}
			staged = append(staged, FileMove{src, p.To})
		}
		if err = moveBatch(staged); err != nil {
			return err
		}
	}
	out := make([]string, 0, len(plan))
	for _, p := range plan {
		out = append(out, p.To)
	}
	e.SelectPaths(out)
	return nil
}
func (e *Explorer) recycleBatch() error {
	paths, err := e.checkedSelection()
	if err != nil {
		return err
	}
	bin := filepath.Join(e.Root, "Recycle Bin")
	plan := []FileMove{}
	seen := map[string]bool{}
	for _, p := range paths {
		if Inside(bin, p) || Inside(p, bin) {
			return errors.New("cannot recycle this item")
		}
		name := filepath.Base(p)
		var dst string
		for i := 1; i <= 1000; i++ {
			candidate := name
			if i > 1 {
				candidate = fmt.Sprintf("%s (%d)", name, i)
			}
			dst, err = e.destination(bin, candidate)
			if err == nil && !seen[strings.ToLower(dst)] {
				break
			}
			if err != nil && !strings.Contains(err.Error(), "already exists") {
				return err
			}
			if i == 1000 {
				return errors.New("no available recycle name")
			}
		}
		seen[strings.ToLower(dst)] = true
		plan = append(plan, FileMove{p, dst})
	}
	if err = moveBatch(plan); err != nil {
		return err
	}
	if e.Recycled == nil {
		e.Recycled = map[string]string{}
	}
	for _, p := range plan {
		e.Recycled[p.To] = p.From
	}
	e.recordUndo(reverseMoves(plan))
	e.Select("")
	return nil
}
func (e *Explorer) restoreBatch() error {
	paths, err := e.checkedSelection()
	if err != nil {
		return err
	}
	var plan []FileMove
	for _, p := range paths {
		old, ok := e.Recycled[p]
		if !ok {
			return errors.New("no original location in preview")
		}
		dst, err := e.destination(filepath.Dir(old), filepath.Base(old))
		if err != nil {
			return err
		}
		plan = append(plan, FileMove{p, dst})
	}
	if err = moveBatch(plan); err != nil {
		return err
	}
	for _, p := range plan {
		delete(e.Recycled, p.From)
	}
	e.Select("")
	return nil
}
func (e *Explorer) UndoMove() error {
	if len(e.Undo) == 0 {
		return errors.New("nothing to undo")
	}
	n := 1
	if len(e.UndoGroups) > 0 {
		n = e.UndoGroups[len(e.UndoGroups)-1]
	}
	if n < 1 || n > len(e.Undo) {
		return errors.New("invalid undo history")
	}
	group := e.Undo[len(e.Undo)-n:]
	plan := make([]FileMove, 0, n)
	for _, m := range group {
		src, err := e.checked(m.From)
		if err != nil {
			return err
		}
		dst, err := e.destination(filepath.Dir(m.To), filepath.Base(m.To))
		if err != nil {
			return err
		}
		plan = append(plan, FileMove{src, dst})
	}
	if err := moveBatch(plan); err != nil {
		return err
	}
	e.Undo = e.Undo[:len(e.Undo)-n]
	if len(e.UndoGroups) > 0 {
		e.UndoGroups = e.UndoGroups[:len(e.UndoGroups)-1]
	}
	for _, m := range plan {
		delete(e.Recycled, m.From)
	}
	e.Select("")
	return nil
}
