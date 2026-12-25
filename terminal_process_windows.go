//go:build windows

package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	createNoWindow                    = 0x08000000
	procThreadAttributePseudoConsole  = 0x00020016
	extendedStartupInfoPresent        = 0x00080000
)

type coord struct {
	X int16
	Y int16
}

type startupInfoEx struct {
	StartupInfo   windows.StartupInfo
	AttributeList *byte
}

var (
	kernel32                      = windows.NewLazySystemDLL("kernel32.dll")
	procCreatePseudoConsole       = kernel32.NewProc("CreatePseudoConsole")
	procResizePseudoConsole       = kernel32.NewProc("ResizePseudoConsole")
	procClosePseudoConsole        = kernel32.NewProc("ClosePseudoConsole")
	procInitProcThreadAttrList    = kernel32.NewProc("InitializeProcThreadAttributeList")
	procUpdateProcThreadAttribute = kernel32.NewProc("UpdateProcThreadAttribute")
	procDeleteProcThreadAttrList  = kernel32.NewProc("DeleteProcThreadAttributeList")
)

func configureTerminalProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
}

type conPTYSession struct {
	hpc     windows.Handle
	process windows.Handle
	thread  windows.Handle
	inPipe  *os.File
	outPipe *os.File
}

func (s *conPTYSession) Resize(cols, rows int) error {
	if s.hpc == 0 || cols <= 0 || rows <= 0 {
		return nil
	}
	c := coord{X: int16(cols), Y: int16(rows)}
	r, _, _ := procResizePseudoConsole.Call(
		uintptr(s.hpc),
		*(*uintptr)(unsafe.Pointer(&c)),
	)
	if r != 0 {
		return fmt.Errorf("ResizePseudoConsole failed: 0x%x", r)
	}
	return nil
}

func (s *conPTYSession) Close() {
	if s.inPipe != nil {
		_ = s.inPipe.Close()
		s.inPipe = nil
	}
	if s.outPipe != nil {
		_ = s.outPipe.Close()
		s.outPipe = nil
	}
	if s.hpc != 0 {
		_, _, _ = procClosePseudoConsole.Call(uintptr(s.hpc))
		s.hpc = 0
	}
	if s.process != 0 {
		_ = windows.TerminateProcess(s.process, 0)
		_ = windows.CloseHandle(s.process)
		s.process = 0
	}
	if s.thread != 0 {
		_ = windows.CloseHandle(s.thread)
		s.thread = 0
	}
}

func (s *conPTYSession) Wait() error {
	if s.process == 0 {
		return nil
	}
	_, err := windows.WaitForSingleObject(s.process, windows.INFINITE)
	return err
}

func defaultWindowsShell() string {
	shell := os.Getenv("ComSpec")
	if shell == "" {
		shell = os.Getenv("COMSPEC")
	}
	if shell == "" {
		windir := os.Getenv("WINDIR")
		if windir == "" {
			windir = `C:\Windows`
		}
		shell = filepath.Join(windir, "System32", "cmd.exe")
	}
	return shell
}

func startNativeTerminal(dir string, cols, rows int) (stdin io.WriteCloser, stdout io.ReadCloser, stderr io.ReadCloser, resize func(int, int) error, closeFn func(), waitFn func() error, err error) {
	if cols <= 0 {
		cols = 100
	}
	if rows <= 0 {
		rows = 24
	}

	// Ensure CreatePseudoConsole exists on this Windows build.
	if err := procCreatePseudoConsole.Find(); err != nil {
		return nil, nil, nil, nil, nil, nil, err
	}

	var ptyInRead, ptyInWrite windows.Handle
	var ptyOutRead, ptyOutWrite windows.Handle
	if err := windows.CreatePipe(&ptyInRead, &ptyInWrite, nil, 0); err != nil {
		return nil, nil, nil, nil, nil, nil, err
	}
	if err := windows.CreatePipe(&ptyOutRead, &ptyOutWrite, nil, 0); err != nil {
		_ = windows.CloseHandle(ptyInRead)
		_ = windows.CloseHandle(ptyInWrite)
		return nil, nil, nil, nil, nil, nil, err
	}

	var hpc windows.Handle
	c := coord{X: int16(cols), Y: int16(rows)}
	r, _, callErr := procCreatePseudoConsole.Call(
		*(*uintptr)(unsafe.Pointer(&c)),
		uintptr(ptyInRead),
		uintptr(ptyOutWrite),
		0,
		uintptr(unsafe.Pointer(&hpc)),
	)
	// ConPTY duplicates these ends; close our copies now.
	_ = windows.CloseHandle(ptyInRead)
	_ = windows.CloseHandle(ptyOutWrite)
	if r != 0 {
		_ = windows.CloseHandle(ptyInWrite)
		_ = windows.CloseHandle(ptyOutRead)
		return nil, nil, nil, nil, nil, nil, fmt.Errorf("CreatePseudoConsole: 0x%x (%v)", r, callErr)
	}

	var attrListSize uintptr
	_, _, _ = procInitProcThreadAttrList.Call(0, 1, 0, uintptr(unsafe.Pointer(&attrListSize)))
	attrBuf := make([]byte, attrListSize)
	attrList := (*byte)(unsafe.Pointer(&attrBuf[0]))
	ok, _, callErr := procInitProcThreadAttrList.Call(
		uintptr(unsafe.Pointer(attrList)),
		1,
		0,
		uintptr(unsafe.Pointer(&attrListSize)),
	)
	if ok == 0 {
		_, _, _ = procClosePseudoConsole.Call(uintptr(hpc))
		_ = windows.CloseHandle(ptyInWrite)
		_ = windows.CloseHandle(ptyOutRead)
		return nil, nil, nil, nil, nil, nil, fmt.Errorf("InitializeProcThreadAttributeList: %v", callErr)
	}
	defer procDeleteProcThreadAttrList.Call(uintptr(unsafe.Pointer(attrList)))

	ok, _, callErr = procUpdateProcThreadAttribute.Call(
		uintptr(unsafe.Pointer(attrList)),
		0,
		procThreadAttributePseudoConsole,
		uintptr(hpc),
		unsafe.Sizeof(hpc),
		0,
		0,
	)
	if ok == 0 {
		_, _, _ = procClosePseudoConsole.Call(uintptr(hpc))
		_ = windows.CloseHandle(ptyInWrite)
		_ = windows.CloseHandle(ptyOutRead)
		return nil, nil, nil, nil, nil, nil, fmt.Errorf("UpdateProcThreadAttribute: %v", callErr)
	}

	shell := defaultWindowsShell()
	cmdLine, err := windows.UTF16PtrFromString(shell)
	if err != nil {
		_, _, _ = procClosePseudoConsole.Call(uintptr(hpc))
		_ = windows.CloseHandle(ptyInWrite)
		_ = windows.CloseHandle(ptyOutRead)
		return nil, nil, nil, nil, nil, nil, err
	}
	var dirPtr *uint16
	if dir != "" {
		dirPtr, _ = windows.UTF16PtrFromString(dir)
	}

	var siEx startupInfoEx
	siEx.StartupInfo.Cb = uint32(unsafe.Sizeof(siEx))
	siEx.AttributeList = attrList

	var pi windows.ProcessInformation
	err = windows.CreateProcess(
		nil,
		cmdLine,
		nil,
		nil,
		false,
		extendedStartupInfoPresent,
		nil,
		dirPtr,
		&siEx.StartupInfo,
		&pi,
	)
	if err != nil {
		_, _, _ = procClosePseudoConsole.Call(uintptr(hpc))
		_ = windows.CloseHandle(ptyInWrite)
		_ = windows.CloseHandle(ptyOutRead)
		return nil, nil, nil, nil, nil, nil, fmt.Errorf("CreateProcess ConPTY: %w", err)
	}

	inFile := os.NewFile(uintptr(ptyInWrite), "conpty-in")
	outFile := os.NewFile(uintptr(ptyOutRead), "conpty-out")
	sess := &conPTYSession{
		hpc:     hpc,
		process: pi.Process,
		thread:  pi.Thread,
		inPipe:  inFile,
		outPipe: outFile,
	}
	return inFile, outFile, nil, sess.Resize, sess.Close, sess.Wait, nil
}
