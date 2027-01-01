package model

import (
	"fmt"
	"strings"
)

type ProcessTreeRow struct {
	Process         Process
	Depth, Children int
	Key             string
	Collapsed       bool
}

func processTreeKey(p Process) string { return fmt.Sprintf("%d:%d", p.PID, p.Created) }

// ParentPID alone is not identity: Windows reuses PIDs. Only show a link
// where both live timestamps are known and the parent is strictly older.
// Duplicate IDs, missing identities, parent exit and malformed cycles become
// separate roots; never infer ancestry from a name or reuse stale state.
func (s *State) ProcessTreeRows() []ProcessTreeRow {
	rows := s.ProcessRows()
	if strings.TrimSpace(s.TaskQuery) != "" {
		out := make([]ProcessTreeRow, 0, len(rows))
		for _, p := range rows {
			out = append(out, ProcessTreeRow{Process: p, Key: processTreeKey(p)})
		}
		return out
	}
	byPID := map[uint32]Process{}
	duplicates := map[uint32]bool{}
	for _, p := range rows {
		if _, ok := byPID[p.PID]; ok {
			duplicates[p.PID] = true
		}
		byPID[p.PID] = p
	}
	kids := map[uint32][]Process{}
	roots := make([]Process, 0, len(rows))
	for _, p := range rows {
		parent, ok := byPID[p.ParentPID]
		if !ok || p.PID == 0 || p.ParentPID == 0 || p.PID == p.ParentPID || duplicates[p.PID] || duplicates[parent.PID] || p.Created == 0 || parent.Created == 0 || parent.Created >= p.Created {
			roots = append(roots, p)
			continue
		}
		kids[parent.PID] = append(kids[parent.PID], p)
	}
	out := make([]ProcessTreeRow, 0, len(rows))
	type item struct {
		p     Process
		depth int
	}
	stack := make([]item, 0, len(rows))
	for i := len(roots) - 1; i >= 0; i-- {
		stack = append(stack, item{roots[i], 0})
	}
	for len(stack) > 0 {
		v := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		p := v.p
		key := processTreeKey(p)
		children := kids[p.PID]
		if duplicates[p.PID] {
			children = nil
		}
		collapsed := len(children) > 0 && s.TaskTreeCollapsed[key]
		out = append(out, ProcessTreeRow{p, v.depth, len(children), key, collapsed})
		if !collapsed {
			for i := len(children) - 1; i >= 0; i-- {
				stack = append(stack, item{children[i], v.depth + 1})
			}
		}
	}
	return out
}

func (s *State) TaskTreeAction(a string) bool {
	switch {
	case a == "task:tree":
		s.TaskTree = !s.TaskTree
		s.TaskScroll = 0
		return true
	case strings.HasPrefix(a, "task:tree-node:"):
		if !s.TaskTree || strings.TrimSpace(s.TaskQuery) != "" {
			return true
		}
		key := strings.TrimPrefix(a, "task:tree-node:")
		for _, r := range s.ProcessTreeRows() {
			if r.Key != key || r.Children == 0 {
				continue
			}
			if s.TaskTreeCollapsed == nil {
				s.TaskTreeCollapsed = map[string]bool{}
			}
			if r.Collapsed {
				delete(s.TaskTreeCollapsed, key)
			} else {
				if len(s.TaskTreeCollapsed) >= 4096 {
					s.TaskTreeCollapsed = map[string]bool{}
				}
				s.TaskTreeCollapsed[key] = true
			}
			break
		}
		return true
	}
	return false
}
