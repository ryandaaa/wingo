//go:build windows && amd64

package native

import (
	"encoding/binary"
	"testing"
	"unicode/utf16"
)

func TestLocalIconPathRefusesRemoteAndDevicePaths(t *testing.T) {
	for _, p := range []string{`\\server\share\a.ico`, `\\?\C:\Windows\a.ico`, `C:\windows\a.exe:stream`, `a.exe`, "https://example.com/a.ico"} {
		if _, ok := localIconPath(p); ok {
			t.Fatal("unsafe icon path", p)
		}
	}
}
func TestShortcutURLIconMetadataOnly(t *testing.T) {
	x := urlIconSpec([]byte("[InternetShortcut]\r\nURL=https://invalid.example/\r\nIconFile=C:\\Apps\\a.ico\r\nIconIndex=-3\r\n"))
	if x.path != `C:\Apps\a.ico` || x.index != -3 {
		t.Fatal(x)
	}
	w := utf16.Encode([]rune("IconFile=C:\\Apps\\b.ico\r\nIconIndex=2\r\n"))
	b := make([]byte, 2+2*len(w))
	b[0] = 0xff
	b[1] = 0xfe
	for i, v := range w {
		binary.LittleEndian.PutUint16(b[2+i*2:], v)
	}
	x = urlIconSpec(b)
	if x.path != `C:\Apps\b.ico` || x.index != 2 {
		t.Fatal(x)
	}
}
