package model

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

// A HWND alone is recyclable. Use the process lifetime, owning thread,
// window class and executable path to identify a real live target. An
// action token additionally includes the displayed title so a stale menu
// cannot operate on a different visible window.
type WindowIdentity struct {
	PID, TID       uint32
	ProcessStarted uint64
	Class, Path    string
}

func (i WindowIdentity) Valid() bool {
	return i.PID != 0 && i.TID != 0 && i.ProcessStarted != 0 && i.Class != "" && i.Path != ""
}
func (i WindowIdentity) Equal(other WindowIdentity) bool {
	return i.Valid() && other.Valid() && i.PID == other.PID && i.TID == other.TID && i.ProcessStarted == other.ProcessStarted && strings.EqualFold(i.Class, other.Class) && normalizedIdentity(i.Path) == normalizedIdentity(other.Path)
}
func (i WindowIdentity) Token(hwnd uint64, title string) string {
	if !i.Valid() || hwnd == 0 {
		return ""
	}
	value := fmt.Sprintf("%d\x00%d\x00%d\x00%d\x00%s\x00%s\x00%s", hwnd, i.PID, i.TID, i.ProcessStarted, strings.ToLower(i.Class), normalizedIdentity(i.Path), title)
	h := sha256.Sum256([]byte(value))
	return hex.EncodeToString(h[:12])
}
func WindowActionTarget(id uint64, token string) string {
	raw := strconv.FormatUint(id, 10)
	if token != "" {
		raw += "/" + token
	}
	return raw
}
func ParseWindowActionTarget(raw string) (uint64, string, bool) {
	value, token, ok := strings.Cut(raw, "/")
	if !ok || len(token) != 24 {
		return 0, "", false
	}
	if _, err := hex.DecodeString(token); err != nil {
		return 0, "", false
	}
	n, err := strconv.ParseUint(value, 10, 64)
	return n, token, err == nil && n != 0
}
