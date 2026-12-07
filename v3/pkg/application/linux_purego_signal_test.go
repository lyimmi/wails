//go:build linux && purego && !android && !server

package application

import (
	"syscall"
	"testing"
	"unsafe"
)

func TestSignalActionLayout(t *testing.T) {
	var action kernelSignalAction
	ptrSize := unsafe.Sizeof(uintptr(0))
	if got, want := unsafe.Offsetof(action.mask), 3*ptrSize; got != want {
		t.Fatalf("signal mask offset = %d, want %d", got, want)
	}
	if got, want := unsafe.Sizeof(action), 3*ptrSize+8; got != want {
		t.Fatalf("signal action size = %d, want %d", got, want)
	}
}

func TestSignalFixPreservesNativeHandler(t *testing.T) {
	read := func(sig syscall.Signal) kernelSignalAction {
		t.Helper()
		var action kernelSignalAction
		_, _, err := syscall.RawSyscall6(syscall.SYS_RT_SIGACTION, uintptr(sig), 0, uintptr(unsafe.Pointer(&action)), 8, 0, 0)
		if err != 0 {
			t.Fatal(err)
		}
		return action
	}
	before := read(syscall.SIGTERM)
	usr1 := read(syscall.SIGUSR1)
	installSignalHandlers()
	after := read(syscall.SIGTERM)
	want := before
	want.flags |= signalOnStack
	if after != want {
		t.Fatalf("handler, restorer or mask changed: before %x, after %x", before, after)
	}
	if got := read(syscall.SIGUSR1); got != usr1 {
		t.Fatalf("JavaScriptCore signal modified: before %x, after %x", usr1, got)
	}
}
