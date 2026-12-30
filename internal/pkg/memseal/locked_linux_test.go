package memseal

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"
	"unsafe"

	"golang.org/x/sys/unix"
)

// T73: the key page and an opened field are locked in RAM and excluded from core dumps.
func TestMemseal_LockedPages(t *testing.T) {
	b, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer b.Destroy()
	checkLocked(t, "key", uintptr(unsafe.Pointer(&b.page[0])))
	sealed, err := b.Seal([]byte("fake-secret"), owner)
	if err != nil {
		t.Fatal(err)
	}
	err = b.Use(sealed, owner, func(p []byte) error {
		checkLocked(t, "opened field", uintptr(unsafe.Pointer(&p[0])))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Where the OS locks 64 KB at most, as on Android, a small value is still locked and a large one still opens.
func TestMemseal_BeyondTheLockLimit(t *testing.T) {
	var was unix.Rlimit
	if err := unix.Getrlimit(unix.RLIMIT_MEMLOCK, &was); err != nil {
		t.Skip(err)
	}
	low := was
	low.Cur = min(was.Cur, 64<<10)
	if err := unix.Setrlimit(unix.RLIMIT_MEMLOCK, &low); err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { _ = unix.Setrlimit(unix.RLIMIT_MEMLOCK, &was) })
	b, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer b.Destroy()
	for _, n := range []int{11, 60 << 10, 256 << 10} {
		plain := bytes.Repeat([]byte("x"), n)
		sealed, err := b.Seal(plain, owner)
		if err != nil {
			t.Fatal(err)
		}
		if err := b.Use(sealed, owner, func(p []byte) error {
			if !bytes.Equal(p, plain) {
				t.Errorf("%d bytes opened as others", n)
			}
			return nil
		}); err != nil {
			t.Errorf("%d bytes: %v", n, err)
		}
	}
}

func checkLocked(t *testing.T, what string, addr uintptr) {
	t.Helper()
	f, err := os.Open("/proc/self/smaps")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	in, locked, dontDump := false, false, false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		var lo, hi uintptr
		if n, _ := fmt.Sscanf(line, "%x-%x", &lo, &hi); n == 2 && strings.Contains(line, " ") && !strings.HasSuffix(strings.Fields(line)[0], ":") {
			in = addr >= lo && addr < hi
			continue
		}
		if !in {
			continue
		}
		if f := strings.Fields(line); len(f) >= 2 && f[0] == "Locked:" && f[1] != "0" {
			locked = true
		}
		if strings.HasPrefix(line, "VmFlags:") && strings.Contains(line, " dd") {
			dontDump = true
		}
	}
	if !locked || !dontDump {
		t.Errorf("%s page: locked=%v dontdump=%v", what, locked, dontDump)
	}
}
