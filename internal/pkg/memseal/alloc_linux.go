package memseal

import (
	"os"

	"golang.org/x/sys/unix"
)

// alloc maps whole pages for n bytes, locks them in RAM and leaves them out of core dumps.
func alloc(n int) ([]byte, error) {
	size := (n/os.Getpagesize() + 1) * os.Getpagesize()
	buf, err := unix.Mmap(-1, 0, size, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_ANON|unix.MAP_PRIVATE)
	if err != nil {
		return nil, err
	}
	if err := unix.Mlock(buf); err != nil {
		_ = unix.Munmap(buf)
		return nil, err
	}
	if err := unix.Madvise(buf, unix.MADV_DONTDUMP); err != nil {
		_ = unix.Munmap(buf)
		return nil, err
	}
	return buf, nil
}

// release zeroes, unlocks and unmaps pages from alloc.
func release(buf []byte) {
	clear(buf)
	_ = unix.Munlock(buf)
	_ = unix.Munmap(buf)
}
