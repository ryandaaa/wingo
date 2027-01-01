//go:build windows && amd64

package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/ryandaaa/wingo/internal/native"
)

func main() {
	seconds := flag.Int("seconds", 20, "read-only gesture observation duration (5–30 seconds)")
	flag.Parse()
	if err := native.RunTouchpadDiagnostic(*seconds); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
