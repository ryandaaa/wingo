//go:build !windows || !amd64

package main

import "fmt"

func main() { fmt.Println("The touchpad diagnostic requires Windows x64.") }
