package model

import (
	"errors"
	"strings"
	"testing"
)

func TestAudioDefaultTransaction(t *testing.T) {
	roles := []string{"A", "B", "C"}
	read := func(role int) (string, error) { return roles[role], nil }
	wait := func(role int, id string) bool { return roles[role] == id }
	writes := 0
	set := func(role int, id string) error { writes++; roles[role] = id; return nil }
	if e := SwitchAudioDefaults("D", AudioRoleIO{read, set, wait}); e != nil || writes != 3 || strings.Join(roles, "") != "DDD" {
		t.Fatal(e, roles)
	}
	roles = []string{"A", "B", "C"}
	fail := func(role int, id string) error {
		if role == 1 && id == "D" {
			return errors.New("refused")
		}
		roles[role] = id
		return nil
	}
	if e := SwitchAudioDefaults("D", AudioRoleIO{read, fail, wait}); e == nil || strings.Join(roles, "") != "ABC" {
		t.Fatal(e, roles)
	}
	roles = []string{"A", "B", "C"}
	failRollback := func(role int, id string) error {
		if role == 1 && id == "D" || role == 0 && id == "A" {
			return errors.New("refused")
		}
		roles[role] = id
		return nil
	}
	if e := SwitchAudioDefaults("D", AudioRoleIO{read, failRollback, wait}); e == nil || !strings.Contains(e.Error(), "may have changed") {
		t.Fatal(e)
	}
}
