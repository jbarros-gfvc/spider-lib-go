package transport

import (
	"sync"
	"time"

	"github.com/jbarros-gfvc/spider-lib-go/protocol"
)

// MockTransport implementa um transporte simulado em memória para testes unitários.
// Registra os bytes enviados, decodifica quadros Spider válidos e responde com
// ACK, NAK ou erro de timeout conforme configurado.
//
// Todos os métodos são seguros para uso concorrente via mutex interno.
type MockTransport struct {
	// ShouldFail faz Receive retornar NAK (0x15) em vez de ACK (0x06).
	ShouldFail bool
	// SimulateTimeout faz Receive retornar erro envolvendo ErrTimeout.
	SimulateTimeout bool

	mu             sync.Mutex
	connected      bool
	sentData       [][]byte
	receivedFrames []protocol.Frame
}

// NewMockTransport cria um novo MockTransport desconectado em estado padrão (retorna ACK).
func NewMockTransport() *MockTransport {
	return &MockTransport{}
}

// Connect marca o transporte simulado como conectado.
func (m *MockTransport) Connect() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.connected = true
	return nil
}

// Disconnect marca o transporte simulado como desconectado.
func (m *MockTransport) Disconnect() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.connected = false
	return nil
}

// Close é um alias idiomático para Disconnect, implementando io.Closer.
func (m *MockTransport) Close() error {
	return m.Disconnect()
}

// IsConnected retorna true se o transporte simulado estiver conectado.
func (m *MockTransport) IsConnected() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.connected
}

// Send armazena uma cópia dos bytes enviados e, se formarem um quadro Spider válido,
// registra o quadro decodificado em ReceivedFrames.
func (m *MockTransport) Send(data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.connected {
		return wrapCommErr("MockTransport não está conectado", nil)
	}

	cp := make([]byte, len(data))
	copy(cp, data)
	m.sentData = append(m.sentData, cp)

	if dest, cmd, payload, err := protocol.ParseFrame(cp); err == nil {
		m.receivedFrames = append(m.receivedFrames, protocol.Frame{
			Dest:    dest,
			Cmd:     cmd,
			Payload: payload,
		})
	}
	return nil
}

// Receive retorna ACK (0x06), NAK (0x15) ou erro de timeout de acordo com a configuração.
func (m *MockTransport) Receive(_ int, _ time.Duration) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.connected {
		return nil, wrapCommErr("MockTransport não está conectado", nil)
	}
	if m.SimulateTimeout {
		return nil, wrapTimeoutErr("timeout simulado", nil)
	}
	if m.ShouldFail {
		return []byte{protocol.NAK}, nil
	}
	return []byte{protocol.ACK}, nil
}

// SentData retorna uma cópia de todos os buffers brutos enviados até o momento.
func (m *MockTransport) SentData() [][]byte {
	m.mu.Lock()
	defer m.mu.Unlock()

	out := make([][]byte, len(m.sentData))
	for i, d := range m.sentData {
		cp := make([]byte, len(d))
		copy(cp, d)
		out[i] = cp
	}
	return out
}

// ReceivedFrames retorna uma cópia de todos os quadros Spider válidos recebidos.
func (m *MockTransport) ReceivedFrames() []protocol.Frame {
	m.mu.Lock()
	defer m.mu.Unlock()

	out := make([]protocol.Frame, len(m.receivedFrames))
	for i, f := range m.receivedFrames {
		payload := make([]byte, len(f.Payload))
		copy(payload, f.Payload)
		out[i] = protocol.Frame{
			Dest:    f.Dest,
			Cmd:     f.Cmd,
			Payload: payload,
		}
	}
	return out
}
