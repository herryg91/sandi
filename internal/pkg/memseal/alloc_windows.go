package memseal

import (
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

// alloc reserves whole pages for n bytes outside the Go heap and locks them in RAM.
//
//nolint:gosec
func alloc(n int) ([]byte, error) {
	size := uintptr((n/os.Getpagesize() + 1) * os.Getpagesize())
	addr, err := windows.VirtualAlloc(0, size, windows.MEM_COMMIT|windows.MEM_RESERVE, windows.PAGE_READWRITE)
	if err != nil {
		return nil, err
	}
	if err := windows.VirtualLock(addr, size); err != nil {
		_ = windows.VirtualFree(addr, 0, windows.MEM_RELEASE)
		return nil, err
	}
	return unsafe.Slice((*byte)(unsafe.Add(nil, addr)), size), nil
}

// release zeroes, unlocks and frees pages from alloc.
//
//nolint:gosec
func release(buf []byte) {
	clear(buf)
	addr := uintptr(unsafe.Pointer(&buf[0]))
	_ = windows.VirtualUnlock(addr, uintptr(len(buf)))
	_ = windows.VirtualFree(addr, 0, windows.MEM_RELEASE)
}
