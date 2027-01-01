//go:build windows

package native

import (
	"errors"
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"os"
	"unsafe"
)

// SDK FILE_STANDARD_INFO, FILE_COMPRESSION_INFO, FILE_ID_INFO.
// Only metadata is queried; file bytes are never read.
type diskFileStandard struct {
	Allocation, EndOfFile    int64
	Links                    uint32
	DeletePending, Directory uint8
	_                        [2]byte
}
type diskCompression struct {
	CompressedSize       int64
	Format               uint16
	Unit, Chunk, Cluster uint8
	_                    [3]byte
}
type diskFileID struct {
	Volume uint64
	ID     [16]byte
}

func measureDiskAllocation(root *os.Root, rel string, observed os.FileInfo) (model.AllocationMeasurement, error) {
	var result model.AllocationMeasurement
	if !model.IndexItemAllowed(observed) || !observed.Mode().IsRegular() {
		return result, errors.New("Not an ordinary file")
	}
	checked, e := root.Lstat(rel)
	if e != nil {
		return result, e
	}
	if !model.IndexItemAllowed(checked) || !checked.Mode().IsRegular() || !os.SameFile(observed, checked) || checked.Size() != observed.Size() {
		return result, errors.New("File identity changed during scan")
	}
	f, e := root.Open(rel)
	if e != nil {
		return result, e
	}
	defer f.Close()
	current, e := f.Stat()
	if e != nil {
		return result, e
	}
	if !model.IndexItemAllowed(current) || !current.Mode().IsRegular() || !os.SameFile(checked, current) || observed.Size() != current.Size() {
		return result, errors.New("File changed during scan")
	}
	handle := windows.Handle(f.Fd())
	var attrs windows.ByHandleFileInformation
	if e = windows.GetFileInformationByHandle(handle, &attrs); e != nil {
		return result, e
	}
	if attrs.FileAttributes&(0x400|0x1000|0x40000|0x400000|0x10) != 0 {
		return result, errors.New("File is not locally measurable")
	}
	var standard diskFileStandard
	if e = windows.GetFileInformationByHandleEx(handle, windows.FileStandardInfo, (*byte)(unsafe.Pointer(&standard)), uint32(unsafe.Sizeof(standard))); e != nil {
		return result, e
	}
	if standard.Allocation < 0 || standard.EndOfFile != current.Size() || standard.Directory != 0 || standard.DeletePending != 0 || standard.Links == 0 {
		return result, errors.New("Invalid or changing allocation")
	}
	result.Bytes = uint64(standard.Allocation)
	result.Links = standard.Links
	if attrs.FileAttributes&(0x800|0x200) != 0 {
		var compressed diskCompression
		if e = windows.GetFileInformationByHandleEx(handle, windows.FileCompressionInfo, (*byte)(unsafe.Pointer(&compressed)), uint32(unsafe.Sizeof(compressed))); e != nil {
			return result, e
		}
		if compressed.CompressedSize < 0 {
			return result, errors.New("Invalid compressed allocation")
		}
		result.Bytes = uint64(compressed.CompressedSize)
	}
	if result.Links > 1 {
		var id diskFileID
		if e = windows.GetFileInformationByHandleEx(handle, windows.FileIdInfo, (*byte)(unsafe.Pointer(&id)), uint32(unsafe.Sizeof(id))); e != nil {
			return result, e
		}
		result.Identity = model.AllocationIdentity{Volume: id.Volume, FileID: id.ID}
	}
	return result, nil
}
