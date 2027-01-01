# WinGo private renderer patch

This directory uses upstream github.com/golang/freetype
v0.0.0-20170609003504-e2365dfdc4a0 (commit e2365dfdc4a0), already the pinned
module in WinGo. Source files of the library and its tests are retained;
upstream standalone examples and commands are not included. A local Go module
manifest and this file were added. The only upstream implementation change
is in raster/paint.go: fully opaque spans write a repeated exact RGBA pixel
instead of executing the existing per-pixel source/over formula, which produces
identical bytes in that case. Partially covered spans and translucent colors
keep the original arithmetic. Additional regression test: raster/opaque_test.go.
The original authors and copyright notices are retained. The FreeType License
is supplied unaltered, as is the alternative license and separately licensed
upstream test font metadata.

This software is based in part on the work of the FreeType Team.
