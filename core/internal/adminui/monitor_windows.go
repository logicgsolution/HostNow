package adminui

import (
	"golang.org/x/sys/windows"
	"time"
	"unsafe"
)

var readMemory = windows.NewLazySystemDLL("kernel32.dll").NewProc("K32GetProcessMemoryInfo")

// Layout of PROCESS_MEMORY_COUNTERS on both 32- and 64-bit Windows.
type memoryCounters struct {
	size, faults     uint32
	peak, workingSet uintptr
	other            [6]uintptr
}

func processStats() (time.Duration, *uint64, bool) {
	handle := windows.CurrentProcess()
	cpu := time.Duration(-1)
	var created, exit, kernel, user windows.Filetime
	if windows.GetProcessTimes(handle, &created, &exit, &kernel, &user) == nil {
		ticks := func(f windows.Filetime) uint64 { return uint64(f.HighDateTime)<<32 | uint64(f.LowDateTime) }
		cpu = time.Duration(ticks(kernel)+ticks(user)) * 100 * time.Nanosecond
	}
	var mem memoryCounters
	mem.size = uint32(unsafe.Sizeof(mem))
	if readMemory.Find() != nil {
		return cpu, nil, false
	}
	ok, _, _ := readMemory.Call(uintptr(handle), uintptr(unsafe.Pointer(&mem)), uintptr(mem.size))
	if ok == 0 {
		return cpu, nil, false
	}
	ram := uint64(mem.workingSet)
	return cpu, &ram, false
}
