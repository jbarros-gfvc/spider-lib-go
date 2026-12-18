//go:build windows

package transport

import (
	"fmt"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	winGenericRead        = 0x80000000
	winGenericWrite       = 0x40000000
	winOpenExisting       = 3
	winFileAttributeNorm  = 0x80
	winInvalidHandleValue = ^uintptr(0)
)

// winDCB corresponde à estrutura DCB da API Win32 (winbase.h).
type winDCB struct {
	DCBlength  uint32
	BaudRate   uint32
	Flags      uint32
	WReserved  uint16
	XonLim     uint16
	XoffLim    uint16
	ByteSize   byte
	Parity     byte
	StopBits   byte
	XonChar    byte
	XoffChar   byte
	ErrorChar  byte
	EofChar    byte
	EvtChar    byte
	WReserved1 uint16
}

// winCommTimeouts corresponde à estrutura COMMTIMEOUTS da API Win32 (winbase.h).
type winCommTimeouts struct {
	ReadIntervalTimeout         uint32
	ReadTotalTimeoutMultiplier  uint32
	ReadTotalTimeoutConstant    uint32
	WriteTotalTimeoutMultiplier uint32
	WriteTotalTimeoutConstant   uint32
}

var (
	modKernel32         = syscall.NewLazyDLL("kernel32.dll")
	procCreateFileW     = modKernel32.NewProc("CreateFileW")
	procCloseHandle     = modKernel32.NewProc("CloseHandle")
	procBuildCommDCBW   = modKernel32.NewProc("BuildCommDCBW")
	procSetCommState    = modKernel32.NewProc("SetCommState")
	procSetCommTimeouts = modKernel32.NewProc("SetCommTimeouts")
	procWriteFile       = modKernel32.NewProc("WriteFile")
	procReadFile        = modKernel32.NewProc("ReadFile")
)

func (s *SerialTransport) connectPlatform() error {
	portPath := s.Port
	if !strings.HasPrefix(portPath, `\\.\`) {
		portPath = `\\.\` + portPath
	}

	pathPtr, err := syscall.UTF16PtrFromString(portPath)
	if err != nil {
		return wrapCommErr(fmt.Sprintf("nome de porta inválido %q", s.Port), err)
	}

	h, _, callErr := procCreateFileW.Call(
		uintptr(unsafe.Pointer(pathPtr)),
		uintptr(winGenericRead|winGenericWrite),
		0,
		0,
		uintptr(winOpenExisting),
		uintptr(winFileAttributeNorm),
		0,
	)
	if h == winInvalidHandleValue || h == 0 {
		return wrapCommErr(fmt.Sprintf("não foi possível abrir porta %s", s.Port), callErr)
	}

	var dcb winDCB
	dcb.DCBlength = uint32(unsafe.Sizeof(dcb))
	dcbDef := fmt.Sprintf("baud=%d parity=N data=8 stop=1", s.effectiveBaudRate())
	dcbPtr, err := syscall.UTF16PtrFromString(dcbDef)
	if err != nil {
		_, _, _ = procCloseHandle.Call(h)
		return wrapCommErr("erro ao preparar configuração DCB", err)
	}

	ok, _, callErr := procBuildCommDCBW.Call(
		uintptr(unsafe.Pointer(dcbPtr)),
		uintptr(unsafe.Pointer(&dcb)),
	)
	if ok == 0 {
		_, _, _ = procCloseHandle.Call(h)
		return wrapCommErr(fmt.Sprintf("erro ao configurar DCB serial para %s", s.Port), callErr)
	}

	ok, _, callErr = procSetCommState.Call(h, uintptr(unsafe.Pointer(&dcb)))
	if ok == 0 {
		_, _, _ = procCloseHandle.Call(h)
		return wrapCommErr(fmt.Sprintf("erro ao aplicar SetCommState na porta %s", s.Port), callErr)
	}

	msTimeout := uint32(s.effectiveTimeout(0).Milliseconds())
	timeouts := winCommTimeouts{
		ReadIntervalTimeout:         50,
		ReadTotalTimeoutMultiplier:  0,
		ReadTotalTimeoutConstant:    msTimeout,
		WriteTotalTimeoutMultiplier: 0,
		WriteTotalTimeoutConstant:   msTimeout,
	}
	ok, _, callErr = procSetCommTimeouts.Call(h, uintptr(unsafe.Pointer(&timeouts)))
	if ok == 0 {
		_, _, _ = procCloseHandle.Call(h)
		return wrapCommErr(fmt.Sprintf("erro ao configurar timeouts na porta %s", s.Port), callErr)
	}

	s.handle = h
	s.connected = true
	return nil
}

func (s *SerialTransport) disconnectPlatform() error {
	h := s.handle
	s.handle = 0
	s.connected = false

	ok, _, callErr := procCloseHandle.Call(h)
	if ok == 0 {
		return wrapCommErr(fmt.Sprintf("erro ao fechar porta %s", s.Port), callErr)
	}
	return nil
}

func (s *SerialTransport) sendPlatform(data []byte) error {
	if len(data) == 0 {
		return nil
	}
	var written uint32
	ok, _, callErr := procWriteFile.Call(
		s.handle,
		uintptr(unsafe.Pointer(&data[0])),
		uintptr(len(data)),
		uintptr(unsafe.Pointer(&written)),
		0,
	)
	if ok == 0 || int(written) != len(data) {
		return wrapCommErr("erro ao transmitir via serial", callErr)
	}
	return nil
}

func (s *SerialTransport) receivePlatform(numBytes int, timeout time.Duration) ([]byte, error) {
	deadline := time.Now().Add(timeout)
	buf := make([]byte, 0, numBytes)
	chunk := make([]byte, numBytes)

	for len(buf) < numBytes {
		if time.Now().After(deadline) {
			return nil, wrapTimeoutErr(fmt.Sprintf("aguardando %d bytes via serial", numBytes), nil)
		}

		remaining := numBytes - len(buf)
		var readBytes uint32
		ok, _, callErr := procReadFile.Call(
			s.handle,
			uintptr(unsafe.Pointer(&chunk[0])),
			uintptr(remaining),
			uintptr(unsafe.Pointer(&readBytes)),
			0,
		)
		if ok == 0 {
			return nil, wrapCommErr("erro de leitura serial", callErr)
		}
		if readBytes > 0 {
			buf = append(buf, chunk[:readBytes]...)
		} else {
			time.Sleep(10 * time.Millisecond)
		}
	}
	return buf, nil
}
