package transport

import (
	"errors"
	"fmt"
	"io"
	"sync"
	"time"
)

// StreamTransport adapta qualquer io.ReadWriter (ex.: bytes.Buffer, net.Conn,
// portas seriais de terceiros) para a interface Transport.
//
// Todos os métodos são seguros para uso concorrente via mutex interno.
type StreamTransport struct {
	stream io.ReadWriter

	mu        sync.Mutex
	connected bool
}

// NewStreamTransport cria um transporte conectado sobre o io.ReadWriter informado.
func NewStreamTransport(stream io.ReadWriter) *StreamTransport {
	return &StreamTransport{
		stream:    stream,
		connected: stream != nil,
	}
}

// Connect marca o stream como conectado.
func (s *StreamTransport) Connect() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.stream == nil {
		return wrapCommErr("stream nulo", nil)
	}
	s.connected = true
	return nil
}

// Disconnect marca o stream como desconectado e chama Close caso ele implemente io.Closer.
func (s *StreamTransport) Disconnect() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.connected = false
	if closer, ok := s.stream.(io.Closer); ok {
		if err := closer.Close(); err != nil {
			return wrapCommErr("erro ao fechar stream", err)
		}
	}
	return nil
}

// Close é um alias idiomático para Disconnect, implementando io.Closer.
func (s *StreamTransport) Close() error {
	return s.Disconnect()
}

// IsConnected retorna true se o stream estiver marcado como conectado.
func (s *StreamTransport) IsConnected() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.connected
}

// Send grava todos os bytes no stream subjacente.
func (s *StreamTransport) Send(data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.connected || s.stream == nil {
		return wrapCommErr("stream não conectado", nil)
	}
	written := 0
	for written < len(data) {
		n, err := s.stream.Write(data[written:])
		if err != nil {
			return wrapCommErr("erro ao escrever no stream", err)
		}
		written += n
	}
	return nil
}

// Receive lê exatamente numBytes do stream subjacente.
// Se o stream retornar EOF antes de completar numBytes, retorna erro envolvendo ErrTimeout.
func (s *StreamTransport) Receive(numBytes int, _ time.Duration) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.connected || s.stream == nil {
		return nil, wrapCommErr("stream não conectado", nil)
	}
	if numBytes <= 0 {
		return []byte{}, nil
	}

	buf := make([]byte, numBytes)
	n, err := io.ReadFull(s.stream, buf)
	if err != nil {
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return nil, wrapTimeoutErr(fmt.Sprintf("stream leu apenas %d de %d bytes", n, numBytes), err)
		}
		return nil, wrapCommErr("erro ao ler do stream", err)
	}
	return buf, nil
}
