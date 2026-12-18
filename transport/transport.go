// Package transport implementa a camada de comunicação de baixo nível com
// painéis eletrônicos Spider (TCP/IP, Serial nativa Windows/Linux, Stream e Mock),
// utilizando exclusivamente a biblioteca padrão do Go.
package transport

import (
	"errors"
	"fmt"
	"time"

	"github.com/jbarros-gfvc/spider-lib-go/protocol"
)

// Constantes padrão de comunicação da camada de transporte.
const (
	DefaultTimeout    = 3 * time.Second
	DefaultRetries    = 2
	DefaultBaudRate   = 4800
	retryBackoffDelay = 100 * time.Millisecond
)

// Erros sentinela da camada de transporte.
// Erros de timeout e NAK também correspondem a ErrCommunication via errors.Is.
var (
	// ErrCommunication indica erro geral de comunicação com o painel Spider.
	ErrCommunication = errors.New("spider: erro de comunicação")
	// ErrTimeout indica que o painel não respondeu dentro do prazo configurado.
	ErrTimeout = errors.New("spider: timeout aguardando resposta")
	// ErrNAK indica que o painel retornou NAK (0x15), rejeitando o quadro.
	ErrNAK = errors.New("spider: painel retornou NAK (0x15)")
)

func wrapCommErr(msg string, cause error) error {
	if cause != nil {
		return fmt.Errorf("%w: %s: %w", ErrCommunication, msg, cause)
	}
	return fmt.Errorf("%w: %s", ErrCommunication, msg)
}

func wrapTimeoutErr(msg string, cause error) error {
	if cause != nil {
		return fmt.Errorf("%w: %w: %s: %w", ErrCommunication, ErrTimeout, msg, cause)
	}
	return fmt.Errorf("%w: %w: %s", ErrCommunication, ErrTimeout, msg)
}

func wrapNAKErr(msg string) error {
	return fmt.Errorf("%w: %w: %s", ErrCommunication, ErrNAK, msg)
}

// Transport define a interface abstrata de comunicação de baixo nível com um painel Spider.
//
// Implementações incluídas: TCPTransport, SerialTransport, StreamTransport e MockTransport.
type Transport interface {
	// Connect abre a conexão física ou lógica do transporte.
	Connect() error
	// Disconnect encerra a conexão aberta e libera os recursos do transporte.
	Disconnect() error
	// IsConnected indica se o transporte possui uma conexão ativa.
	IsConnected() bool
	// Send transmite todos os bytes informados pelo transporte.
	Send(data []byte) error
	// Receive lê exatamente numBytes do transporte respeitando o timeout informado.
	// Se timeout <= 0, o transporte utiliza seu timeout padrão configurado.
	Receive(numBytes int, timeout time.Duration) ([]byte, error)
}

// SendFrame envia um quadro Spider através de t e aguarda a confirmação ACK (0x06).
//
// Se t não estiver conectado, Connect é chamado automaticamente antes do envio.
// Em caso de NAK (0x15), timeout ou erro de comunicação, realiza até retries
// tentativas adicionais (total de retries+1 envios) com intervalo de 100ms.
// Retorna nil ao receber ACK ou o último erro ocorrido após esgotar as tentativas.
func SendFrame(t Transport, frame []byte, timeout time.Duration, retries int) error {
	if t == nil {
		return wrapCommErr("transporte nulo", nil)
	}
	if retries < 0 {
		retries = 0
	}
	if timeout <= 0 {
		timeout = DefaultTimeout
	}

	if !t.IsConnected() {
		if err := t.Connect(); err != nil {
			return err
		}
	}

	var lastErr error
	for attempt := 0; attempt <= retries; attempt++ {
		err := trySendOnce(t, frame, timeout, attempt+1)
		if err == nil {
			return nil
		}
		if !errors.Is(err, ErrCommunication) {
			return err
		}
		lastErr = err
		if attempt < retries {
			time.Sleep(retryBackoffDelay)
		}
	}

	return lastErr
}

func trySendOnce(t Transport, frame []byte, timeout time.Duration, attempt int) error {
	if err := t.Send(frame); err != nil {
		return err
	}
	resp, err := t.Receive(1, timeout)
	if err != nil {
		return err
	}
	if len(resp) == 0 {
		return wrapTimeoutErr(fmt.Sprintf("sem resposta do painel na tentativa %d", attempt), nil)
	}

	switch resp[0] {
	case protocol.ACK:
		return nil
	case protocol.NAK:
		return wrapNAKErr(fmt.Sprintf("tentativa %d rejeitada", attempt))
	default:
		return wrapCommErr(fmt.Sprintf("resposta inesperada: 0x%02X", resp[0]), nil)
	}
}
