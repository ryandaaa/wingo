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
	strict := flag.Bool("require-three", false, "fail unless all four three-finger directions are verified on one device")
	flag.Parse()
	var err error
	if *strict {
		err = native.RunTouchpadPreflight(*seconds)
	} else {
		err = native.RunTouchpadDiagnostic(*seconds)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
