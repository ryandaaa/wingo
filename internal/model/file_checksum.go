package model

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
)

// Stream a known ordinary file, never load the entire contents into memory.
// The caller pins the native file identity and verifies metadata before copy.
func SHA256FileContent(ctx context.Context, r io.Reader, size int64) (string, error) {
	if size < 0 {
		return "", errors.New("invalid file size")
	}
	sum := sha256.New()
	buf := make([]byte, 256*1024)
	var read int64
	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		n, err := r.Read(buf)
		if n > 0 {
			if int64(n) > size-read {
				return "", errors.New("file grew while hashing")
			}
			read += int64(n)
			sum.Write(buf[:n])
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
		if n == 0 {
			return "", io.ErrNoProgress
		}
	}
	if read != size {
		return "", errors.New("file changed while hashing")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return hex.EncodeToString(sum.Sum(nil)), nil
}
