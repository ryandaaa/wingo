package model

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf16"
)

const RegistryListLimit = 1024
const RegistryValueLimit = 64 << 10

type RegistryLocation struct {
	Hive  string
	Parts []string
}

var RegistryHives = []string{"HKCU", "HKLM", "HKCR", "HKU", "HKCC"}

func ParseRegistryLocation(text string) (RegistryLocation, error) {
	text = strings.TrimSpace(text)
	if text == "" || len(text) > 2048 || strings.ContainsRune(text, 0) || strings.HasPrefix(text, "\\\\") {
		return RegistryLocation{}, errors.New("Enter a local registry path")
	}
	parts := strings.Split(strings.TrimSuffix(text, "\\"), "\\")
	hive := strings.ToUpper(parts[0])
	switch hive {
	case "HKEY_CURRENT_USER":
		hive = "HKCU"
	case "HKEY_LOCAL_MACHINE":
		hive = "HKLM"
	case "HKEY_CLASSES_ROOT":
		hive = "HKCR"
	case "HKEY_USERS":
		hive = "HKU"
	case "HKEY_CURRENT_CONFIG":
		hive = "HKCC"
	}
	valid := false
	for _, v := range RegistryHives {
		valid = valid || v == hive
	}
	if !valid || len(parts) > 65 {
		return RegistryLocation{}, errors.New("Unsupported registry hive or path depth")
	}
	for _, v := range parts[1:] {
		if !RegistryChildName(v) {
			return RegistryLocation{}, errors.New("Invalid registry subkey")
		}
	}
	return RegistryLocation{Hive: hive, Parts: append([]string{}, parts[1:]...)}, nil
}
func RegistryChildName(s string) bool {
	return s != "" && s != "." && s != ".." && len([]rune(s)) <= 255 && !strings.ContainsAny(s, "\\\x00\r\n")
}
func (r RegistryLocation) String() string {
	if len(r.Parts) == 0 {
		return r.Hive
	}
	return r.Hive + "\\" + strings.Join(r.Parts, "\\")
}
func (r RegistryLocation) Parent() RegistryLocation {
	if len(r.Parts) > 0 {
		r.Parts = append([]string{}, r.Parts[:len(r.Parts)-1]...)
	}
	return r
}
func (r RegistryLocation) Child(n string) (RegistryLocation, bool) {
	if !RegistryChildName(n) || len(r.Parts) >= 64 {
		return r, false
	}
	r.Parts = append(append([]string{}, r.Parts...), n)
	return r, true
}

type RegistryValueMeta struct {
	ID, Name string
	Kind     uint32
	Size     int
	Known    bool
}

func RegistryValueID(key, name string) string {
	h := sha256.Sum256([]byte(strings.ToUpper(key) + "\x00" + strings.ToUpper(name)))
	return fmt.Sprintf("%x", h[:12])
}
func RegistryTypeName(kind uint32) string {
	switch kind {
	case 0:
		return "REG_NONE"
	case 1:
		return "REG_SZ"
	case 2:
		return "REG_EXPAND_SZ"
	case 3:
		return "REG_BINARY"
	case 4:
		return "REG_DWORD"
	case 5:
		return "REG_DWORD_BIG_ENDIAN"
	case 6:
		return "REG_LINK"
	case 7:
		return "REG_MULTI_SZ"
	case 11:
		return "REG_QWORD"
	default:
		return fmt.Sprintf("Type %d", kind)
	}
}
func (v RegistryValueMeta) DisplayName() string {
	if v.Name == "" {
		return "(Default)"
	}
	return v.Name
}

type RegistrySnapshot struct {
	Key      string
	Children []string
	Values   []RegistryValueMeta
	Partial  bool
	Error    string
}
type RegistryValueDetail struct {
	Key                   string
	Meta                  RegistryValueMeta
	Text, CopyText, Error string
	Truncated             bool
}
type RegistryState struct {
	Key, Address, Query, Selected, Status          string
	Snapshot                                       RegistrySnapshot
	Detail                                         RegistryValueDetail
	Loading, DetailLoading                         bool
	Progress, KeyScroll, ValueScroll, DetailScroll int
	Back, Forward                                  []string
}

func (s *RegistryState) Init() {
	if s.Key == "" {
		s.Key = "HKCU"
		s.Address = s.Key
	}
}
func (s *RegistryState) Navigate(key string) bool {
	loc, e := ParseRegistryLocation(key)
	if e != nil {
		s.Status = e.Error()
		return false
	}
	dest := loc.String()
	if strings.EqualFold(s.Key, dest) {
		s.Address = s.Key
		return false
	}
	if s.Key != "" {
		s.Back = append(s.Back, s.Key)
		if len(s.Back) > 64 {
			s.Back = s.Back[len(s.Back)-64:]
		}
	}
	s.Forward = nil
	s.setKey(dest)
	return true
}
func (s *RegistryState) setKey(key string) {
	s.Key = key
	s.Address = key
	s.Query = ""
	s.Selected = ""
	s.Detail = RegistryValueDetail{}
	s.Snapshot = RegistrySnapshot{}
	s.KeyScroll = 0
	s.ValueScroll = 0
	s.DetailScroll = 0
	s.Loading = true
	s.DetailLoading = false
	s.Progress = 0
	s.Status = ""
}
func (s *RegistryState) NavigateBack() bool {
	if len(s.Back) == 0 {
		return false
	}
	i := len(s.Back) - 1
	dest := s.Back[i]
	s.Back = s.Back[:i]
	s.Forward = append(s.Forward, s.Key)
	s.setKey(dest)
	return true
}
func (s *RegistryState) NavigateForward() bool {
	if len(s.Forward) == 0 {
		return false
	}
	i := len(s.Forward) - 1
	dest := s.Forward[i]
	s.Forward = s.Forward[:i]
	s.Back = append(s.Back, s.Key)
	s.setKey(dest)
	return true
}
func (s RegistryState) Children() []string {
	var out []string
	q := strings.ToLower(s.Query)
	for _, v := range s.Snapshot.Children {
		if strings.Contains(strings.ToLower(v), q) {
			out = append(out, v)
		}
	}
	sort.Strings(out)
	return out
}
func (s RegistryState) Values() []RegistryValueMeta {
	var out []RegistryValueMeta
	q := strings.ToLower(s.Query)
	for _, v := range s.Snapshot.Values {
		if strings.Contains(strings.ToLower(v.DisplayName()+" "+RegistryTypeName(v.Kind)), q) {
			out = append(out, v)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}
func (s RegistryState) SelectedValue() (RegistryValueMeta, bool) {
	for _, v := range s.Values() {
		if s.Selected != "" && v.ID == s.Selected && v.Known {
			return v, true
		}
	}
	return RegistryValueMeta{}, false
}
func (s *RegistryState) Apply(v RegistrySnapshot) bool {
	if !strings.EqualFold(v.Key, s.Key) {
		return false
	}
	s.Snapshot = v
	s.Loading = false
	if _, ok := s.SelectedValue(); !ok {
		s.Selected = ""
		s.Detail = RegistryValueDetail{}
	}
	return true
}
func (s *RegistryState) ApplyDetail(v RegistryValueDetail) bool {
	meta, ok := s.SelectedValue()
	if !ok || !strings.EqualFold(v.Key, s.Key) || v.Meta.ID != meta.ID || v.Meta.Kind != meta.Kind || v.Meta.Size != meta.Size {
		return false
	}
	s.Detail = v
	s.DetailLoading = false
	return true
}
func DecodeRegistryValue(meta RegistryValueMeta, key string, raw []byte) (RegistryValueDetail, error) {
	d := RegistryValueDetail{Key: key, Meta: meta}
	if len(raw) > RegistryValueLimit || len(raw) != meta.Size {
		return d, errors.New("Registry value changed or exceeds the read limit")
	}
	switch meta.Kind {
	case 1, 2, 6, 7:
		if len(raw)%2 != 0 {
			return d, errors.New("Malformed UTF-16 registry value")
		}
		u := make([]uint16, len(raw)/2)
		for i := range u {
			u[i] = binary.LittleEndian.Uint16(raw[i*2:])
		}
		text := strings.TrimRight(string(utf16.Decode(u)), "\x00")
		if meta.Kind == 7 {
			text = strings.ReplaceAll(text, "\x00", "\n")
		} else {
			text = strings.ReplaceAll(text, "\x00", "␀")
		}
		d.CopyText = text
		d.Text = text
	case 4:
		if len(raw) != 4 {
			return d, errors.New("Invalid DWORD record")
		}
		v := binary.LittleEndian.Uint32(raw)
		d.Text = fmt.Sprintf("0x%08X (%d)", v, v)
		d.CopyText = d.Text
	case 5:
		if len(raw) != 4 {
			return d, errors.New("Invalid big-endian DWORD record")
		}
		v := binary.BigEndian.Uint32(raw)
		d.Text = fmt.Sprintf("0x%08X (%d)", v, v)
		d.CopyText = d.Text
	case 11:
		if len(raw) != 8 {
			return d, errors.New("Invalid QWORD record")
		}
		v := binary.LittleEndian.Uint64(raw)
		d.Text = fmt.Sprintf("0x%016X (%d)", v, v)
		d.CopyText = d.Text
	default:
		encode := func(b []byte) string {
			str := strings.ToUpper(hex.EncodeToString(b))
			var out strings.Builder
			for i := 0; i < len(str); i += 2 {
				if i > 0 {
					if i%32 == 0 {
						out.WriteByte('\n')
					} else {
						out.WriteByte(' ')
					}
				}
				out.WriteString(str[i : i+2])
			}
			return out.String()
		}
		d.CopyText = encode(raw)
		d.Text = encode(raw[:min(len(raw), 512)])
		d.Truncated = len(raw) > 512
	}
	if len(d.Text) > 16000 {
		r := []rune(d.Text)
		d.Text = string(r[:min(8000, len(r))])
		d.Truncated = true
	}
	return d, nil
}
