package model

import (
	"fmt"
	"image"
	"testing"
)

func TestTypeIconKeysAndBounds(t *testing.T) {
	for name, want := range map[string]string{"private.pdf": "file.pdf", "my.PDF": "file.pdf", "noextension": "file", "login.url": "file", "shortcut.lnk": "file", "foo.😬": "file", "foo.abcdef1234567890123456": "file"} {
		if got := TypeIconKey(name); got != want {
			t.Fatalf("%q => %q want %q", name, got, want)
		}
		if !TypeIconProbeValid(want) {
			t.Fatal(want)
		}
	}
	for _, bad := range []string{"C:\\Users\\secret.pdf", "//host/share/a.pdf", "file.foo/bar", "file.lnk", "file...", "https://x", "file.pdf:secret"} {
		if TypeIconProbeValid(bad) {
			t.Fatal("probe accepted", bad)
		}
	}
	var c TypeIconCache
	c.GetOrRequest("secret.pdf", true)
	c.GetOrRequest("other.PDF", true)
	q := c.TakeRequests()
	if len(q) != 1 || q[0] != "file.pdf" {
		t.Fatal(q)
	}
	im := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if !c.Apply(TypeIconResult{q[0], im}) || c.GetOrRequest("third.pdf", true) != im {
		t.Fatal("icon cache")
	}
	for i := 0; i < 10; i++ {
		for j := 0; j < 100; j++ {
			c.GetOrRequest(fmt.Sprintf("a.e%d", i*100+j), true)
		}
		req := c.TakeRequests()
		if len(req) > typeIconPendingLimit {
			t.Fatal("pending overflow")
		}
		for _, k := range req {
			c.Apply(TypeIconResult{Key: k})
		}
	}
	if len(c.values) != typeIconLimit {
		t.Fatal("cache cap", len(c.values))
	}
	if c.Apply(TypeIconResult{Key: "file.unknown"}) {
		t.Fatal("unsolicited result accepted")
	}
}
