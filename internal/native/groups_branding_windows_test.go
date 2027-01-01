//go:build windows

package native

import (
	"os"
	"testing"
)

func TestInternalGroupBrandingVerifiedExecutable(t *testing.T) {
	own, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	refs, _ := groupRefs([]windowApp{
		{Handle: 1, Name: "WinGo", Title: "files.", Path: own},
		{Handle: 2, Name: "WinGo", Title: "WinGo Files", Path: own},
		{Handle: 3, Name: "Unrelated", Title: "files.", Path: "C:/Other.exe"},
		{Handle: 4, Name: "WinGo", Title: "WinGo Bloom dock", Path: own},
	}, nil, false)
	for _, i := range []int{0, 1} {
		if refs[i].Name != "Files" || refs[i].AppID != "WinGo.Internal.Files" {
			t.Fatal("own group identity changed", refs[i])
		}
	}
	if refs[2].Name != "Unrelated" || refs[2].AppID != "" || refs[3].AppID != "" {
		t.Fatal("external or recovery window incorrectly classified")
	}
}
