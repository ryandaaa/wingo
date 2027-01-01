package assets

import "embed"

//go:embed *.ttf wallpaper.png icons/*.png bloom-art/*.png emoji-atlas.png emoji-catalog.json
var FS embed.FS
