# Referência da API — `spider-lib-go`

Importação única recomendada (re-exporta toda a API via `exports.go`):

```go
import spider "github.com/jbarros-gfvc/spider-lib-go"
```

Os subpacotes também podem ser importados diretamente quando desejado:

```go
import (
    "github.com/jbarros-gfvc/spider-lib-go/protocol"
    "github.com/jbarros-gfvc/spider-lib-go/transport"
)
```

---

## Constantes de Protocolo (`protocol/protocol.go`)

### Controle de Transmissão

| Constante | Valor | Descrição |
|---|---|---|
| `SOH` | `0x01` | Start of Header |
| `STX` | `0x02` | Start of Text |
| `ETX` | `0x03` | End of Text |
| `ACK` | `0x06` | Confirmação positiva |
| `NAK` | `0x15` | Rejeição / erro de transmissão |

### Comandos (`CMD`) e Limites

| Constante | Valor | Descrição |
|---|---|---|
| `CmdStartSending` | `0x02` | Inicia transmissão de arquivo |
| `CmdStopSending` | `0x04` | Finaliza transmissão de arquivo |
| `CmdSendChar` | `0x80` | Bloco do arquivo de comunicação |
| `CmdQuickMessage` | `0x82` | Mensagem rápida (`QuickMessage`) |
| `CmdOutQuickMessage` | `0x83` | Cancela mensagem rápida (`OutQuickMessage`) |
| `MaxPayloadSize` | `240` | Tamanho máximo do payload em bytes |
| `MaxDestination` | `0x20` | Endereço máximo de destino (1 a 32) |

### Padrões de Transporte e Cliente (`transport/transport.go` e `exports.go`)

| Constante | Pacote | Valor | Descrição |
|---|---|---|---|
| `DefaultTimeout` | `transport` / `spider` | `3 * time.Second` | Timeout padrão de leitura/conexão |
| `DefaultRetries` | `transport` / `spider` | `2` | Retentativas padrão em caso de NAK/timeout |
| `DefaultBaudRate` | `transport` / `spider` | `4800` | Baud rate padrão Spider (8N1) |
| `DefaultDest` | `spider` | `byte(1)` | Endereço de destino padrão do `Client` |

---

## Tipos Enumerados (`protocol/protocol.go`)

- **`Speed` (`byte`):** `Speed1` (`0xC1`), `Speed2` (`0xC2`), `Speed3` (`0xC3`), `Speed4` (`0xC4`).
- **`Cursor` (`byte`):** `CursorTopLine` (`0xC5`), `CursorBottomLine` (`0xC6`), `CursorCenter` (`0xC7`), `CursorFixBottomEditTop` (`0xC8`), `CursorFixTopEditBottom` (`0xC9`).
- **`Effect` (`byte`):** `EffectClock` (`0x9A`), `EffectCalendar` (`0x9B`), `EffectPause` (`0x9C`), `EffectBlink` (`0x9D`), `EffectOverlay` (`0x9E`), `EffectRollUp` (`0x9F`), `EffectRollDown` (`0xA0`), `EffectOpenRight` (`0xA1`), `EffectBeepRelayOn` (`0xA2`), `EffectLines` (`0xA3`), `EffectPoints` (`0xA4`), `EffectOpenWindow` (`0xA5`), `EffectCloseWindow` (`0xA6`), `EffectPacman` (`0xA7`), `EffectTurtle` (`0xA8`), `EffectGuillotine` (`0xA9`), `EffectRotate` (`0xAA`), `EffectLetterByLetter` (`0xAB`), `EffectZoom` (`0xAC`), `EffectTemperature` (`0xAD`), `EffectCountdown` (`0xAE`), `EffectRelayOff` (`0x83`).
- **`Font` (`byte`):** `Font1`..`Font1ExpandedDouble` (`0x00`..`0x03`), `Font2`..`Font2ExpandedDouble` (`0x04`..`0x07`), `Font3`..`Font3ExpandedDouble` (`0x08`..`0x0B`).
- **`Color` (`byte`):** `ColorGreenDim` (`0xAF`) até `ColorYellowShadowGreen` (`0xC0`), incluindo `ColorGreenBright`, `ColorGreenLime`, `ColorYellow`, `ColorAmber`, `ColorOrange`, `ColorRedDim`, `ColorRedBright`, `ColorGradient`, combinações com fundo (`ColorRedOnYellow`, `ColorRedOnGreen`, `ColorGreenOnRed`) e sombras.
- **`PreRecordedGraphic` (`byte`):** `GraphicPhone` (`0xCA`), `GraphicHearts` (`0xCB`), `GraphicHelicopter` (`0xCC`), `GraphicAirplane` (`0xCD`), `GraphicScooter` (`0xCE`), `GraphicBicycle` (`0xCF`), `GraphicCar` (`0xD0`), `GraphicGlasses` (`0xD1`), `GraphicHouse` (`0xD2`), `GraphicKey` (`0xD3`).

---

## Funções de Protocolo e QuickMessage

- `EncodeText(text string) []byte` — converte string UTF-8 para bytes da tabela Spider (`AccentMap`; não mapeados viram `'?'`).
- `CalculateBCC(data []byte) byte` — calcula BCC de `STX` até `ETX` inclusive.
- `BuildFrame(dest byte, cmd byte, payload []byte) ([]byte, error)` — monta quadro completo validando destino e limite de 240 bytes.
- `ParseFrame(frame []byte) (dest byte, cmd byte, payload []byte, err error)` — valida cabeçalho, terminador, tamanho e BCC de um quadro.
- `FormatQuickMessagePayload(content []byte, durationSeconds int) ([]byte, error)` — prefixa byte de duração (`0x30`..`0xFF`) ao conteúdo em bytes.
- `FormatQuickMessageTextPayload(text string, durationSeconds int) ([]byte, error)` — codifica `text` e formata o payload.
- `BuildQuickMessageFrame(dest byte, content []byte, durationSeconds int) ([]byte, error)` — gera quadro `CMD 0x82` a partir de bytes.
- `BuildQuickMessageTextFrame(dest byte, text string, durationSeconds int) ([]byte, error)` — gera quadro `CMD 0x82` a partir de texto.
- `BuildOutQuickMessageFrame(dest byte) ([]byte, error)` — gera quadro `CMD 0x83`.

---

## `MessageBuilder` (`builder.go`)

- `NewMessageBuilder() *MessageBuilder`
- `Text(s string) *MessageBuilder`
- `Color(c Color) *MessageBuilder`
- `Speed(s Speed) *MessageBuilder`
- `Cursor(c Cursor) *MessageBuilder`
- `Font(f Font) *MessageBuilder`
- `Effect(e Effect) *MessageBuilder`
- `Graphic(g PreRecordedGraphic) *MessageBuilder`
- `GraphicRaw(code byte) *MessageBuilder`
- `Pause(times ...int) *MessageBuilder`
- `Blink() *MessageBuilder`
- `Clock(times ...int) *MessageBuilder`
- `Calendar(times ...int) *MessageBuilder`
- `Raw(data ...byte) *MessageBuilder`
- `Clear() *MessageBuilder`
- `Len() int`
- `Build() []byte`

---

## Camada de Transporte (`transport/`)

### Interface `Transport`

```go
type Transport interface {
    Connect() error
    Disconnect() error
    IsConnected() bool
    Send(data []byte) error
    Receive(numBytes int, timeout time.Duration) ([]byte, error)
}
```

### Função Auxiliar

- `SendFrame(t Transport, frame []byte, timeout time.Duration, retries int) error` — conecta se necessário, envia o quadro, aguarda `ACK` e realiza até `retries` retentativas com intervalo de `100ms` em caso de `ErrCommunication`.

### Implementações

- `NewTCPTransport(host string, port int, timeout time.Duration) *TCPTransport`
- `NewSerialTransport(port string, baudRate int, timeout time.Duration) *SerialTransport`
- `NewStreamTransport(stream io.ReadWriter) *StreamTransport`
- `NewMockTransport() *MockTransport` — expõe `ShouldFail`, `SimulateTimeout`, `SentData() [][]byte` e `ReceivedFrames() []Frame`.

---

## `Client` (`client.go`)

### Construtores e Opções de Cliente

- `NewClient(transport Transport, opts ...ClientOption) *Client`
- `NewTCPClient(host string, port int, opts ...ClientOption) *Client`
- `NewSerialClient(port string, baudRate int, opts ...ClientOption) *Client`
- Opções (`ClientOption`): `WithDefaultDest(dest byte)`, `WithDefaultTimeout(timeout time.Duration)`, `WithDefaultRetries(retries int)`.

### Métodos e Opções de Envio

- `Connect() error`, `Disconnect() error`, `Close() error`
- `SendFrame(cmd byte, payload []byte, opts ...SendOption) error`
- `SendQuickMessage(text string, durationSeconds int, opts ...SendOption) error`
- `SendQuickMessageBytes(content []byte, durationSeconds int, opts ...SendOption) error`
- `SendQuickMessageBuilder(builder *MessageBuilder, durationSeconds int, opts ...SendOption) error`
- `CancelQuickMessage(opts ...SendOption) error`
- `SetRelay(active bool, opts ...SendOption) error`
- Opções (`SendOption`): `WithDest(dest byte)`, `WithRetries(retries int)`, `WithTimeout(timeout time.Duration)`.

---

## Erros Sentinela

Verificáveis com `errors.Is`:

| Erro | Camada | Condição |
|---|---|---|
| `ErrInvalidDestination` | Protocolo | `dest < 1` ou `dest > 32` |
| `ErrPayloadTooLarge` | Protocolo / QuickMessage | Payload maior que 240 bytes |
| `ErrInvalidFrame` | Protocolo | Quadro curto, `SOH`/`STX`/`ETX` ou `NCHAR` inválidos |
| `ErrInvalidBCC` | Protocolo | Divergência no byte de checksum BCC |
| `ErrCommunication` | Transporte | Erro geral de transporte (também envolve `ErrTimeout` e `ErrNAK`) |
| `ErrTimeout` | Transporte | Tempo limite excedido aguardando resposta ou EOF prematuro |
| `ErrNAK` | Transporte | Painel retornou `NAK` (`0x15`) |
