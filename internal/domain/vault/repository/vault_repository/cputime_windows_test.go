package vault_repository_test

import (
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var queryProcessCycleTime = windows.NewLazySystemDLL("kernel32.dll").NewProc("QueryProcessCycleTime")

// cpuTime is the processor time that this process has used on all its threads, counted in processor
// cycles: only ratios of it mean anything. GetProcessTimes moves in steps of about 16 ms, too coarse here.
func cpuTime(t *testing.T) time.Duration {
	t.Helper()
	var cycles uint64
	ok, _, err := queryProcessCycleTime.Call(uintptr(windows.CurrentProcess()), uintptr(unsafe.Pointer(&cycles))) // #nosec G103 -- the call fills cycles
	if ok == 0 {
		t.Fatal(err)
	}
	return time.Duration(cycles) // #nosec G115 -- far below the limit in a test's life
}
