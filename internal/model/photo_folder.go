package model

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type PhotoFolderResult struct {
	Paths   []string
	Partial bool
}

// Read only directory entries in bounded batches. No image decoding, stat
// of every photo, or recursion. The caller owns the open directory.
func ReadPhotoFolder(ctx context.Context, dir *os.File, root string, maxPhotos, maxEntries int) (PhotoFolderResult, error) {
	var out PhotoFolderResult
	if maxPhotos < 1 || maxEntries < 1 {
		return out, nil
	}
	seen := 0
	for seen < maxEntries && len(out.Paths) < maxPhotos {
		if e := ctx.Err(); e != nil {
			return PhotoFolderResult{}, e
		}
		batch, e := dir.ReadDir(min(128, maxEntries-seen))
		seen += len(batch)
		for _, v := range batch {
			if len(out.Paths) == maxPhotos {
				out.Partial = true
				break
			}
			if v.Type().IsRegular() && IsPhoto(v.Name()) {
				out.Paths = append(out.Paths, filepath.Join(root, v.Name()))
			}
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			return PhotoFolderResult{}, e
		}
		if len(batch) == 0 {
			break
		}
	}
	if seen >= maxEntries || len(out.Paths) >= maxPhotos {
		out.Partial = true
	}
	sort.Slice(out.Paths, func(i, j int) bool { return strings.ToLower(out.Paths[i]) < strings.ToLower(out.Paths[j]) })
	return out, nil
}
