package transport

import (
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"sync"
	"time"
)

// TCPTransport implementa Transport sobre conexões TCP/IP nativas (net.Conn).
//
// Todos os métodos são seguros para uso concorrente via mutex interno.
type TCPTransport struct {
	Host    string
	Port    int
	Timeout time.Duration

	mu   sync.Mutex
	conn net.Conn
}

// NewTCPTransport cria um transporte TCP/IP para o host e porta especificados.
// Se timeout <= 0, utiliza DefaultTimeout (3s).
func NewTCPTransport(host string, port int, timeout time.Duration) *TCPTransport {
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	return &TCPTransport{
		Host:    host,
		Port:    port,
		Timeout: timeout,
	}
}

// Connect estabelece a conexão TCP com o painel Spider.
func (t *TCPTransport) Connect() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.conn != nil {
		return nil
	}

	timeout := t.effectiveTimeout(0)
	addr := net.JoinHostPort(t.Host, strconv.Itoa(t.Port))
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return wrapCommErr(fmt.Sprintf("falha ao conectar TCP %s", addr), err)
	}
	t.conn = conn
	return nil
}

// Disconnect fecha a conexão TCP ativa.
func (t *TCPTransport) Disconnect() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.conn == nil {
		return nil
	}
	err := t.conn.Close()
	t.conn = nil
	if err != nil {
		return wrapCommErr("erro ao fechar conexão TCP", err)
	}
	return nil
}

// Close é um alias idiomático para Disconnect, implementando io.Closer.
func (t *TCPTransport) Close() error {
	return t.Disconnect()
}

// IsConnected retorna true se a conexão TCP estiver aberta.
func (t *TCPTransport) IsConnected() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.conn != nil
}

// Send transmite todos os bytes de data pela conexão TCP.
func (t *TCPTransport) Send(data []byte) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.conn == nil {
		return wrapCommErr("transporte TCP não está conectado", nil)
	}

	_ = t.conn.SetWriteDeadline(time.Now().Add(t.effectiveTimeout(0)))
	written := 0
	for written < len(data) {
		n, err := t.conn.Write(data[written:])
		if err != nil {
			return wrapCommErr("erro ao enviar dados TCP", err)
		}
		written += n
	}
	return nil
}

// Receive lê exatamente numBytes da conexão TCP respeitando o timeout informado.
func (t *TCPTransport) Receive(numBytes int, timeout time.Duration) ([]byte, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.conn == nil {
		return nil, wrapCommErr("transporte TCP não está conectado", nil)
	}
	if numBytes <= 0 {
		return []byte{}, nil
	}

	effective := t.effectiveTimeout(timeout)
	_ = t.conn.SetReadDeadline(time.Now().Add(effective))

	buf := make([]byte, numBytes)
	_, err := io.ReadFull(t.conn, buf)
	if err != nil {
		var netErr net.Error
		if errors.As(err, &netErr) && netErr.Timeout() {
			return nil, wrapTimeoutErr(fmt.Sprintf("aguardando %d bytes via TCP", numBytes), err)
		}
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return nil, wrapTimeoutErr("conexão TCP encerrada antes de completar leitura", err)
		}
		return nil, wrapCommErr("erro na recepção TCP", err)
	}
	return buf, nil
}

func (t *TCPTransport) effectiveTimeout(override time.Duration) time.Duration {
	if override > 0 {
		return override
	}
	if t.Timeout > 0 {
		return t.Timeout
	}
	return DefaultTimeout
}
