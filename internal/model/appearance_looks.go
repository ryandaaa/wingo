package model

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strconv"
	"strings"
)

// Looks contain only visual choices. They never store wallpaper paths,
// brightness, reduced-motion, shortcuts, folders or desktop positions.
type AppearanceLook struct {
	Dark                     bool
	Accent, AccentMode, Tone string
}

type AppearanceLooks struct {
	Slots    [3]*AppearanceLook
	Previous *AppearanceLook
}

func LookFromPreferences(p Preferences) AppearanceLook {
	v := AppearanceLook{Dark: p.Dark, Accent: strings.ToLower(p.Accent), AccentMode: p.AccentMode, Tone: p.Tone}
	if !validColor(v.Accent) {
		v.Accent = DefaultBloomAccent
	}
	if v.AccentMode != WallpaperAccentMode {
		v.AccentMode = ""
	}
	if !validLookTone(v.Tone) {
		v.Tone = "Tray"
	}
	return v
}
func validLookTone(v string) bool {
	switch v {
	case "Tray", "Mist", "Pine", "Stone", "Original":
		return true
	}
	return false
}
func (v AppearanceLook) valid() bool {
	return validColor(v.Accent) && (v.AccentMode == "" || v.AccentMode == WallpaperAccentMode) && validLookTone(v.Tone)
}
func (v AppearanceLook) Apply(p Preferences) Preferences {
	p.Dark, p.Accent, p.AccentMode, p.Tone = v.Dark, v.Accent, v.AccentMode, v.Tone
	return p
}
func LookToken(v *AppearanceLook) string {
	if v == nil {
		return "empty"
	}
	b, _ := json.Marshal(v)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:16])
}
func AppearanceLooksPath(config string) string { return config + ".looks" }

type looksWire struct {
	Version  int
	Slots    []*AppearanceLook
	Previous *AppearanceLook
}

func LoadAppearanceLooks(config string) (AppearanceLooks, error) {
	var c AppearanceLooks
	f, e := os.Open(AppearanceLooksPath(config))
	if os.IsNotExist(e) {
		return c, nil
	}
	if e != nil {
		return c, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, 4097))
	if e != nil {
		return c, e
	}
	if len(b) > 4096 {
		return c, os.ErrInvalid
	}
	var wire looksWire
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if e = d.Decode(&wire); e != nil {
		return c, e
	}
	if d.Decode(new(any)) != io.EOF || wire.Version != 1 || len(wire.Slots) != len(c.Slots) {
		return c, os.ErrInvalid
	}
	for _, v := range wire.Slots {
		if v != nil && !v.valid() {
			return c, os.ErrInvalid
		}
	}
	if wire.Previous != nil && !wire.Previous.valid() {
		return c, os.ErrInvalid
	}
	copy(c.Slots[:], wire.Slots)
	c.Previous = wire.Previous
	return c, nil
}
func saveAppearanceLooks(config string, c AppearanceLooks) error {
	b, e := json.Marshal(looksWire{1, c.Slots[:], c.Previous})
	if e != nil {
		return e
	}
	if len(b) > 4096 {
		return os.ErrInvalid
	}
	return writePrefsAtomic(AppearanceLooksPath(config), b)
}

// Caller holds the ordinary preferences mutex. Reject stale slot tokens and
// stale displayed source appearance rather than overwriting a second Studio
// window's changes. Save/replace only touches the companion; applying only
// changes the four visual fields in the latest persisted preferences.
func ApplyAppearanceLook(config, action string, observed Preferences) (Preferences, AppearanceLooks, error) {
	var c AppearanceLooks
	if config == "" {
		return observed, c, errors.New("Look storage unavailable")
	}
	c, e := LoadAppearanceLooks(config)
	if e != nil {
		return observed, c, e
	}
	p, e := LoadPreferences(config)
	if os.IsNotExist(e) {
		p = observed
	} else if e != nil {
		return observed, c, e
	}
	parts := strings.Split(action, ":")
	if len(parts) != 4 || parts[0] != "looks" {
		return p, c, errors.New("Invalid look action")
	}
	var target *AppearanceLook
	index := -1
	if parts[2] == "previous" {
		target = c.Previous
		if parts[1] != "apply" {
			return p, c, errors.New("Previous look cannot be replaced")
		}
	} else {
		n, err := strconv.Atoi(parts[2])
		if err != nil || n < 1 || n > len(c.Slots) || strconv.Itoa(n) != parts[2] {
			return p, c, errors.New("Invalid look slot")
		}
		index = n - 1
		target = c.Slots[index]
	}
	if parts[3] != LookToken(target) {
		return p, c, errors.New("Saved look changed; select it again")
	}
	current := LookFromPreferences(p)
	switch parts[1] {
	case "save":
		if index < 0 || current != LookFromPreferences(observed) {
			return p, c, errors.New("Current appearance changed; try again")
		}
		c.Slots[index] = &current
		if e = saveAppearanceLooks(config, c); e != nil {
			return p, AppearanceLooks{}, e
		}
	case "apply":
		if target == nil {
			return p, c, errors.New("No saved look")
		}
		if *target == current {
			return p, c, nil
		}
		if index >= 0 {
			c.Previous = &current
			// Save the previous look before changing active preferences.
			if e = saveAppearanceLooks(config, c); e != nil {
				return p, AppearanceLooks{}, e
			}
		}
		next := target.Apply(p)
		if e = SavePreferences(config, next); e != nil {
			return p, c, e
		}
		p = next
	default:
		return p, c, errors.New("Invalid look action")
	}
	return p, c, nil
}
