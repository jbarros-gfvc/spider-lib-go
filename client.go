package spider

import (
	"fmt"
	"time"

	"github.com/jbarros-gfvc/spider-lib-go/protocol"
	"github.com/jbarros-gfvc/spider-lib-go/transport"
)

// ClientOption configura parâmetros opcionais na criação de um Client.
type ClientOption func(*Client)

// WithDefaultDest define o endereço de destino padrão (1 a 32) do cliente.
func WithDefaultDest(dest byte) ClientOption {
	return func(c *Client) {
		c.DefaultDest = dest
	}
}

// WithDefaultTimeout define o timeout padrão de recepção do cliente.
func WithDefaultTimeout(timeout time.Duration) ClientOption {
	return func(c *Client) {
		if timeout > 0 {
			c.DefaultTimeout = timeout
		}
	}
}

// WithDefaultRetries define o número padrão de retentativas em caso de NAK ou timeout.
func WithDefaultRetries(retries int) ClientOption {
	return func(c *Client) {
		if retries >= 0 {
			c.DefaultRetries = retries
		}
	}
}

type sendConfig struct {
	dest    byte
	hasDest bool
	retries int
	hasRet  bool
	timeout time.Duration
}

// SendOption sobrescreve parâmetros de uma operação individual de envio no Client.
type SendOption func(*sendConfig)

// WithDest sobrescreve o endereço de destino (1 a 32) para esta chamada.
func WithDest(dest byte) SendOption {
	return func(cfg *sendConfig) {
		cfg.dest = dest
		cfg.hasDest = true
	}
}

// WithRetries sobrescreve a quantidade de retentativas para esta chamada.
func WithRetries(retries int) SendOption {
	return func(cfg *sendConfig) {
		cfg.retries = retries
		cfg.hasRet = true
	}
}

// WithTimeout sobrescreve o timeout de espera por ACK para esta chamada.
func WithTimeout(timeout time.Duration) SendOption {
	return func(cfg *sendConfig) {
		cfg.timeout = timeout
	}
}

// Client é o cliente de alto nível para envio de comandos e mensagens a painéis Spider.
//
// A segurança para uso concorrente depende da implementação de Transport subjacente
// (TCPTransport, SerialTransport, StreamTransport e MockTransport são seguros para
// uso concorrente).
type Client struct {
	Transport      Transport
	DefaultDest    byte
	DefaultTimeout time.Duration
	DefaultRetries int
}

// NewClient cria um Client utilizando o transporte informado e opções opcionais.
// Valores padrão: DefaultDest=1, DefaultTimeout=3s, DefaultRetries=2.
func NewClient(t Transport, opts ...ClientOption) *Client {
	c := &Client{
		Transport:      t,
		DefaultDest:    DefaultDest,
		DefaultTimeout: DefaultTimeout,
		DefaultRetries: DefaultRetries,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	return c
}

// NewTCPClient cria um Client configurado com TCPTransport nativo.
func NewTCPClient(host string, port int, opts ...ClientOption) *Client {
	c := NewClient(nil, opts...)
	c.Transport = transport.NewTCPTransport(host, port, c.DefaultTimeout)
	return c
}

// NewSerialClient cria um Client configurado com SerialTransport nativo (RS-232/RS-485).
// Se baudRate <= 0, utiliza DefaultBaudRate (4800 bps).
func NewSerialClient(port string, baudRate int, opts ...ClientOption) *Client {
	c := NewClient(nil, opts...)
	c.Transport = transport.NewSerialTransport(port, baudRate, c.DefaultTimeout)
	return c
}

// Connect abre a conexão no transporte configurado.
func (c *Client) Connect() error {
	if c.Transport == nil {
		return fmt.Errorf("%w: transporte não configurado", transport.ErrCommunication)
	}
	return c.Transport.Connect()
}

// Disconnect encerra a conexão no transporte configurado.
func (c *Client) Disconnect() error {
	if c.Transport == nil {
		return nil
	}
	return c.Transport.Disconnect()
}

// Close é um alias idiomático para Disconnect, permitindo uso direto com defer.
func (c *Client) Close() error {
	return c.Disconnect()
}

// SendFrame monta e envia um quadro arbitrário do protocolo Spider e aguarda ACK.
func (c *Client) SendFrame(cmd byte, payload []byte, opts ...SendOption) error {
	dest, timeout, retries := c.resolveSendOptions(opts)
	frame, err := protocol.BuildFrame(dest, cmd, payload)
	if err != nil {
		return err
	}
	return transport.SendFrame(c.Transport, frame, timeout, retries)
}

// SendQuickMessage envia uma mensagem rápida de texto (CMD 0x82) com codificação
// automática de caracteres acentuados.
//
// durationSeconds: 0 para permanente, ou 1 a 207 segundos.
func (c *Client) SendQuickMessage(text string, durationSeconds int, opts ...SendOption) error {
	return c.SendQuickMessageBytes(protocol.EncodeText(text), durationSeconds, opts...)
}

// SendQuickMessageBytes envia uma mensagem rápida (CMD 0x82) a partir de um payload
// em bytes já codificado.
func (c *Client) SendQuickMessageBytes(content []byte, durationSeconds int, opts ...SendOption) error {
	dest, timeout, retries := c.resolveSendOptions(opts)
	frame, err := protocol.BuildQuickMessageFrame(dest, content, durationSeconds)
	if err != nil {
		return err
	}
	return transport.SendFrame(c.Transport, frame, timeout, retries)
}

// SendQuickMessageBuilder envia uma mensagem rápida (CMD 0x82) construída com MessageBuilder.
func (c *Client) SendQuickMessageBuilder(builder *MessageBuilder, durationSeconds int, opts ...SendOption) error {
	if builder == nil {
		return c.SendQuickMessageBytes(nil, durationSeconds, opts...)
	}
	return c.SendQuickMessageBytes(builder.Build(), durationSeconds, opts...)
}

// CancelQuickMessage encerra a mensagem rápida ativa (CMD 0x83) e restaura a
// programação residente gravada na memória do painel.
func (c *Client) CancelQuickMessage(opts ...SendOption) error {
	dest, timeout, retries := c.resolveSendOptions(opts)
	frame, err := protocol.BuildOutQuickMessageFrame(dest)
	if err != nil {
		return err
	}
	return transport.SendFrame(c.Transport, frame, timeout, retries)
}

// SetRelay ativa ou desativa o relé / buzzer do painel por meio de uma QuickMessage de 1s.
func (c *Client) SetRelay(active bool, opts ...SendOption) error {
	effect := protocol.EffectRelayOff
	if active {
		effect = protocol.EffectBeepRelayOn
	}
	builder := NewMessageBuilder().Effect(effect)
	return c.SendQuickMessageBuilder(builder, 1, opts...)
}

func (c *Client) resolveSendOptions(opts []SendOption) (dest byte, timeout time.Duration, retries int) {
	cfg := sendConfig{
		dest:    c.DefaultDest,
		retries: c.DefaultRetries,
		timeout: c.DefaultTimeout,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if !cfg.hasDest && cfg.dest == 0 {
		cfg.dest = DefaultDest
	}
	if cfg.timeout <= 0 {
		cfg.timeout = DefaultTimeout
	}
	if !cfg.hasRet && cfg.retries < 0 {
		cfg.retries = DefaultRetries
	}
	return cfg.dest, cfg.timeout, cfg.retries
}
