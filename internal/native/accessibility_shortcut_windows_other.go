//go:build windows && !amd64

package native

import "fmt"

func assistiveShortcut(string, bool) error {
	return fmt.Errorf("Use Windows Accessibility settings on this architecture")
}
