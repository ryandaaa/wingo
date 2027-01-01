module github.com/ryandaaa/wingo

go 1.24.1

toolchain go1.24.4

require (
	github.com/bodgit/sevenzip v1.6.1
	github.com/fogleman/gg v1.3.0
	github.com/ledongthuc/pdf v0.0.0-20261209143936-5d80f2d4399e
	golang.org/x/image v0.26.0
	golang.org/x/sys v0.32.0
)

require (
	github.com/andybalholm/brotli v1.1.1 // indirect
	github.com/bodgit/plumbing v1.3.0 // indirect
	github.com/bodgit/windows v1.0.1 // indirect
	github.com/golang/freetype v0.0.0-20170609003504-e2365dfdc4a0 // indirect
	github.com/hashicorp/golang-lru/v2 v2.0.7 // indirect
	github.com/klauspost/compress v1.17.11 // indirect
	github.com/pierrec/lz4/v4 v4.1.22 // indirect
	github.com/spf13/afero v1.11.0 // indirect
	github.com/ulikunitz/xz v0.5.12 // indirect
	go4.org v0.0.0-20200411211856-f5505b9728dd // indirect
	golang.org/x/text v0.34.0 // indirect
)

// Pinned upstream library with an exact opaque-span presentation fast path.
replace github.com/golang/freetype => ./third_party/freetype
