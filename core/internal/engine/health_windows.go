package engine

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

func freeSpace(path string) *uint64 {
	p, err := windows.UTF16PtrFromString(path)
	var available uint64
	if err != nil || windows.GetDiskFreeSpaceEx(p, &available, nil, nil) != nil {
		return nil
	}
	return &available
}

var powerStatus = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetSystemPowerStatus")

func batteryStatus() (*int, bool) {
	var status struct {
		AC, Flags, Percent, Saver byte
		Life, Full                uint32
	}
	ok, _, _ := powerStatus.Call(uintptr(unsafe.Pointer(&status)))
	if ok == 0 || status.Percent > 100 || status.Flags&128 != 0 {
		return nil, false
	}
	pct := int(status.Percent)
	return &pct, status.AC == 1
}
