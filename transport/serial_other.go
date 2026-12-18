//go:build !windows && !linux

package transport

import (
	"runtime"
	"time"
)

func (s *SerialTransport) connectPlatform() error {
	return wrapCommErr("transporte serial nativo não suportado em "+runtime.GOOS+" (use StreamTransport ou TCPTransport)", nil)
}

func (s *SerialTransport) disconnectPlatform() error {
	s.connected = false
	return nil
}

func (s *SerialTransport) sendPlatform(_ []byte) error {
	return wrapCommErr("transporte serial nativo não suportado em "+runtime.GOOS, nil)
}

func (s *SerialTransport) receivePlatform(_ int, _ time.Duration) ([]byte, error) {
	return nil, wrapCommErr("transporte serial nativo não suportado em "+runtime.GOOS, nil)
}
