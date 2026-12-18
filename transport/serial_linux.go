//go:build linux

package transport

import (
	"errors"
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

const (
	linuxTCGETS = 0x5401
	linuxTCSETS = 0x5402
)

func linuxBaudFlag(baud int) uint32 {
	switch baud {
	case 1200:
		return syscall.B1200
	case 2400:
		return syscall.B2400
	case 4800:
		return syscall.B4800
	case 9600:
		return syscall.B9600
	case 19200:
		return syscall.B19200
	case 38400:
		return syscall.B38400
	case 57600:
		return syscall.B57600
	case 115200:
		return syscall.B115200
	default:
		return syscall.B4800
	}
}

func (s *SerialTransport) connectPlatform() error {
	fd, err := syscall.Open(s.Port, syscall.O_RDWR|syscall.O_NOCTTY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return wrapCommErr(fmt.Sprintf("falha ao abrir porta serial POSIX %s", s.Port), err)
	}

	var attrs syscall.Termios
	if _, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(fd),
		uintptr(linuxTCGETS),
		uintptr(unsafe.Pointer(&attrs)),
	); errno != 0 {
		_ = syscall.Close(fd)
		return wrapCommErr(fmt.Sprintf("falha ao ler termios de %s", s.Port), errno)
	}

	baud := linuxBaudFlag(s.effectiveBaudRate())
	vtime := int(s.effectiveTimeout(0).Milliseconds() / 100)
	if vtime > 255 {
		vtime = 255
	}
	if vtime < 1 {
		vtime = 1
	}

	// Configura modo raw 8N1.
	attrs.Iflag = 0
	attrs.Oflag = 0
	attrs.Cflag = syscall.CS8 | syscall.CREAD | syscall.CLOCAL | baud
	attrs.Lflag = 0
	attrs.Ispeed = baud
	attrs.Ospeed = baud
	attrs.Cc[syscall.VMIN] = 0
	attrs.Cc[syscall.VTIME] = uint8(vtime)

	if _, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(fd),
		uintptr(linuxTCSETS),
		uintptr(unsafe.Pointer(&attrs)),
	); errno != 0 {
		_ = syscall.Close(fd)
		return wrapCommErr(fmt.Sprintf("falha ao aplicar termios em %s", s.Port), errno)
	}

	s.handle = uintptr(fd)
	s.connected = true
	return nil
}

func (s *SerialTransport) disconnectPlatform() error {
	fd := int(s.handle)
	s.handle = 0
	s.connected = false

	if err := syscall.Close(fd); err != nil {
		return wrapCommErr(fmt.Sprintf("erro ao fechar porta serial %s", s.Port), err)
	}
	return nil
}

func (s *SerialTransport) sendPlatform(data []byte) error {
	fd := int(s.handle)
	total := 0
	for total < len(data) {
		n, err := syscall.Write(fd, data[total:])
		if err != nil {
			if errors.Is(err, syscall.EAGAIN) || errors.Is(err, syscall.EWOULDBLOCK) {
				time.Sleep(5 * time.Millisecond)
				continue
			}
			return wrapCommErr("erro ao gravar dados na porta serial POSIX", err)
		}
		if n <= 0 {
			return wrapCommErr("nenhum byte gravado na porta serial POSIX", nil)
		}
		total += n
	}
	return nil
}

func (s *SerialTransport) receivePlatform(numBytes int, timeout time.Duration) ([]byte, error) {
	fd := int(s.handle)
	deadline := time.Now().Add(timeout)
	buf := make([]byte, 0, numBytes)
	chunk := make([]byte, numBytes)

	for len(buf) < numBytes {
		if time.Now().After(deadline) {
			return nil, wrapTimeoutErr(fmt.Sprintf("aguardando %d bytes via serial", numBytes), nil)
		}

		n, err := syscall.Read(fd, chunk[:numBytes-len(buf)])
		if err != nil {
			if errors.Is(err, syscall.EAGAIN) || errors.Is(err, syscall.EWOULDBLOCK) {
				time.Sleep(10 * time.Millisecond)
				continue
			}
			return nil, wrapCommErr("erro de leitura na porta serial POSIX", err)
		}
		if n > 0 {
			buf = append(buf, chunk[:n]...)
		} else {
			time.Sleep(10 * time.Millisecond)
		}
	}
	return buf, nil
}
