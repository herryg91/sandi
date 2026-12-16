// Package hardening keeps other processes out of OnePass's memory and turns core dumps off (research R21).
package hardening

import "golang.org/x/sys/windows"

// SYSTEM keeps full access. Owner Rights (OW) gets PROCESS_ALL_ACCESS without VM_READ, VM_WRITE,
// VM_OPERATION, CREATE_THREAD, DUP_HANDLE, WRITE_DAC and WRITE_OWNER; naming OW also drops the owner's implicit WRITE_DAC.
const processDACL = "D:P(A;;GA;;;SY)(A;;0x13FF85;;;OW)"

// Apply replaces the process DACL so same-user processes cannot read, write or inject into this one.
func Apply() error {
	sd, err := windows.SecurityDescriptorFromString(processDACL)
	if err != nil {
		return err
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	return windows.SetSecurityInfo(windows.CurrentProcess(), windows.SE_KERNEL_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil)
}
