package transport

import (
	"sync"
	"time"
)

// SerialTransport implementa comunicação serial RS-232 / RS-485 utilizando
// exclusivamente syscalls nativas do sistema operacional (zero dependências externas):
//   - Windows: API kernel32 (CreateFileW, BuildCommDCBW, SetCommState, SetCommTimeouts, ReadFile, WriteFile)
//   - Linux: syscalls POSIX (open, ioctl TCGETS/TCSETS com 8N1, read, write)
//
// Todos os métodos são seguros para uso concorrente via mutex interno.
type SerialTransport struct {
	Port     string
	BaudRate int
	Timeout  time.Duration

	mu        sync.Mutex
	handle    uintptr
	connected bool
}

// NewSerialTransport cria um transporte serial para a porta especificada
// (ex.: "COM1" no Windows ou "/dev/ttyUSB0" no Linux).
// Se baudRate <= 0, utiliza DefaultBaudRate (4800 bps, padrão Spider 8N1).
// Se timeout <= 0, utiliza DefaultTimeout (3s).
func NewSerialTransport(port string, baudRate int, timeout time.Duration) *SerialTransport {
	if baudRate <= 0 {
		baudRate = DefaultBaudRate
	}
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	return &SerialTransport{
		Port:     port,
		BaudRate: baudRate,
		Timeout:  timeout,
	}
}

// Connect abre e configura a porta serial em modo 8N1.
func (s *SerialTransport) Connect() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.connected {
		return nil
	}
	return s.connectPlatform()
}

// Disconnect fecha o descritor da porta serial.
func (s *SerialTransport) Disconnect() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.connected {
		return nil
	}
	return s.disconnectPlatform()
}

// Close é um alias idiomático para Disconnect, implementando io.Closer.
func (s *SerialTransport) Close() error {
	return s.Disconnect()
}

// IsConnected retorna true se a porta serial estiver aberta.
func (s *SerialTransport) IsConnected() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.connected
}

// Send transmite todos os bytes pela porta serial.
func (s *SerialTransport) Send(data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.connected {
		return wrapCommErr("porta serial não conectada", nil)
	}
	return s.sendPlatform(data)
}

// Receive lê exatamente numBytes da porta serial respeitando o timeout informado.
func (s *SerialTransport) Receive(numBytes int, timeout time.Duration) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.connected {
		return nil, wrapCommErr("porta serial não conectada", nil)
	}
	if numBytes <= 0 {
		return []byte{}, nil
	}
	return s.receivePlatform(numBytes, s.effectiveTimeout(timeout))
}

func (s *SerialTransport) effectiveTimeout(override time.Duration) time.Duration {
	if override > 0 {
		return override
	}
	if s.Timeout > 0 {
		return s.Timeout
	}
	return DefaultTimeout
}

func (s *SerialTransport) effectiveBaudRate() int {
	if s.BaudRate > 0 {
		return s.BaudRate
	}
	return DefaultBaudRate
}
