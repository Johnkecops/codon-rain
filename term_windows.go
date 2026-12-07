//go:build windows

// Raw key input and ANSI output on Windows through kernel32 (no dependency).
// ponytail: not tested on a real Windows console; needs Windows 10 or later for ANSI codes.
package main

import (
	"syscall"
	"unsafe"
)

var (
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	getMode  = kernel32.NewProc("GetConsoleMode")
	setMode  = kernel32.NewProc("SetConsoleMode")
)

const (
	enableProcessedInput  = 0x1
	enableLineInput       = 0x2
	enableEchoInput       = 0x4
	enableVTInput         = 0x200
	enableProcessedOutput = 0x1
	enableVTProcessing    = 0x4
)

func mode(h syscall.Handle) (uint32, error) {
	var m uint32
	if r, _, err := getMode.Call(uintptr(h), uintptr(unsafe.Pointer(&m))); r == 0 {
		return 0, err
	}
	return m, nil
}

func rawMode() (func(), error) {
	in, out := syscall.Stdin, syscall.Stdout
	inOld, err := mode(in)
	if err != nil {
		return nil, err
	}
	outOld, err := mode(out)
	if err != nil {
		return nil, err
	}
	inNew := inOld&^(enableProcessedInput|enableLineInput|enableEchoInput) | enableVTInput
	setMode.Call(uintptr(in), uintptr(inNew))
	setMode.Call(uintptr(out), uintptr(outOld|enableProcessedOutput|enableVTProcessing))
	return func() {
		setMode.Call(uintptr(in), uintptr(inOld))
		setMode.Call(uintptr(out), uintptr(outOld))
	}, nil
}
