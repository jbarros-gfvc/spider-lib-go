# spider-lib-go

[![Go Version](https://img.shields.io/badge/go-1.22%2B-00ADD8.svg)](https://go.dev/)
[![Zero Dependencies](https://img.shields.io/badge/dependencies-zero-brightgreen.svg)](go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

Biblioteca Go sem dependências externas (**stdlib pura**) para comunicação e controle de painéis eletrônicos de LED **Spider** via **RS-232**, **RS-485** e **TCP/IP**.

Port idiomático em Go da biblioteca [`spider-lib-python`](https://github.com/jbarros-gfvc/spider-lib-python), desenvolvido com base estrita no manual oficial do protocolo Spider.

---

## Recursos

- **Zero dependências externas**: utiliza apenas a biblioteca padrão do Go (`net`, `syscall`, `io`, `sync`, `errors`, `time`).
- **Compatibilidade multiplataforma**:
  - **Windows**: API nativa `kernel32.dll` (`CreateFileW`, `BuildCommDCBW`, `SetCommState`, `SetCommTimeouts`, `ReadFile`, `WriteFile`).
  - **Linux**: syscalls POSIX nativas (`open`, `ioctl` `TCGETS`/`TCSETS` em modo 8N1, `read`, `write`).
  - **Outros sistemas**: suporte completo via `TCPTransport` e `StreamTransport`.
- **Transportes inclusos**:
  - `SerialTransport`: comunicação nativa com portas seriais (`COMx` ou `/dev/ttyUSBx`).
  - `TCPTransport`: conexão direta via `net.Conn` TCP/IP.
  - `StreamTransport`: adaptação de qualquer `io.ReadWriter` (`bytes.Buffer`, conexões customizadas, drivers seriais de terceiros).
  - `MockTransport`: transporte em memória para simulações e testes unitários.
- **Protocolo Spider completo**:
  - Enquadramento e validação de frames (`SOH`, `STX`, `DEST`, `CMD`, `NCHAR`, `Payload`, `ETX`, `BCC`).
  - Verificação de redundância (BCC de `STX` até `ETX` inclusive).
  - Tabela completa de conversão para caracteres acentuados nativos do painel (`Ç`, `ç`, `á`, `ã`, `é`, `ó`, `ñ`, etc.).
  - Tipos dedicados para cores (`Color`), velocidades (`Speed`), fontes (`Font`), efeitos (`Effect`), cursor (`Cursor`) e gráficos pré-gravados (`PreRecordedGraphic`).
- **Comandos de Alto Nível (`Client`)**:
  - **Mensagem Rápida (`SendQuickMessage`, `SendQuickMessageBytes`, `SendQuickMessageBuilder` — CMD `0x82`)** temporizada (1 a 207s) ou permanente (`0`).
  - **Cancelamento (`CancelQuickMessage` — CMD `0x83`)** para retorno imediato à programação residente.
  - **Controle de Relé / Buzzer (`SetRelay(true/false)`)**.
- **`MessageBuilder`**: construtor fluente para compor mensagens complexas com cores, fontes, posicionamentos, gráficos e efeitos.
- **Concorrência segura**: todos os transportes inclusos protegem estado e I/O com `sync.Mutex`.

---

## Estrutura de Pacotes

```text
spider-lib-go/
├── client.go / builder.go / exports.go   # Pacote raiz spider (fachada de importação única)
├── protocol/                             # Constantes, enums, acentuação, BCC, frames e QuickMessage
└── transport/                            # Interface Transport, TCP, Serial (Win/Linux), Stream e Mock
```

---

## Pré-requisitos

- **Go 1.22+**

## Instalação

```bash
go get github.com/jbarros-gfvc/spider-lib-go
```

---

## Exemplos de Uso

### 1. Comunicação Serial (RS-232 / RS-485)

Padrão Spider: **4800 bps, 8 data bits, sem paridade, 1 stop bit (8N1)**.

```go
package main

import (
	"log"

	spider "github.com/jbarros-gfvc/spider-lib-go"
)

func main() {
	// Windows: "COM1", "COM2"... | Linux: "/dev/ttyUSB0", "/dev/ttyS0"...
	client := spider.NewSerialClient("COM1", 4800, spider.WithDefaultDest(1))
	defer client.Close()

	// Envia mensagem rápida temporizada por 5 segundos
	if err := client.SendQuickMessage("ATENÇÃO: VEÍCULO NA BALANÇA", 5); err != nil {
		log.Fatal(err)
	}
}
```

### 2. Conexão TCP/IP

Para painéis com módulo Ethernet ou conversores Serial-IP:

```go
client := spider.NewTCPClient("192.168.1.100", 4001, spider.WithDefaultDest(1))
defer client.Close()

// Mensagem permanente (durationSeconds = 0)
if err := client.SendQuickMessage("PRODUÇÃO INICIADA", 0); err != nil {
	log.Fatal(err)
}
```

### 3. Mensagem Formatada com `MessageBuilder`

```go
msg := spider.NewMessageBuilder().
	Cursor(spider.CursorCenter).
	Font(spider.Font2).
	Color(spider.ColorYellow).
	Text("ALERTA: ").
	Color(spider.ColorRedBright).
	Text("ÁREA RESTRITA").
	Effect(spider.EffectBlink).
	Pause(2)

client := spider.NewSerialClient("COM1", 4800)
defer client.Close()

if err := client.SendQuickMessageBuilder(msg, 10); err != nil {
	log.Fatal(err)
}
```

### 4. Exemplo Completo (Duas Linhas, Gráfico, Cor, Pisca e Relógio)

```go
msg := spider.NewMessageBuilder().
	// Linha superior: ícone de carro + texto amarelo
	Cursor(spider.CursorTopLine).
	Font(spider.Font2).
	Graphic(spider.GraphicCar).
	Color(spider.ColorYellow).
	Text(" BALANÇA 01").
	// Linha inferior: peso em verde forte dobrado
	Cursor(spider.CursorBottomLine).
	Font(spider.Font2DoubleWidth).
	Color(spider.ColorGreenBright).
	Text("38.450 KG").
	// Pisca, pausa e relógio
	Blink().
	Pause(2).
	Clock()

client := spider.NewSerialClient("COM1", 4800)
defer client.Close()

if err := client.SendQuickMessageBuilder(msg, 15); err != nil {
	log.Fatal(err)
}
```

### 5. Controle de Relé / Buzzer e Cancelamento

```go
client := spider.NewSerialClient("COM1", 4800)
defer client.Close()

// Liga relé / alarme sonoro
_ = client.SetRelay(true)

// Desliga relé
_ = client.SetRelay(false)

// Cancela mensagem rápida e restaura programação residente
_ = client.CancelQuickMessage()
```

### 6. Sobrescrevendo Opções por Chamada e Tratamento de Erros

```go
err := client.SendQuickMessage(
	"PAINEL 02",
	5,
	spider.WithDest(2),
	spider.WithRetries(3),
	spider.WithTimeout(2*time.Second),
)
if errors.Is(err, spider.ErrTimeout) {
	log.Println("painel não respondeu a tempo")
} else if errors.Is(err, spider.ErrNAK) {
	log.Println("painel rejeitou o quadro (NAK)")
} else if errors.Is(err, spider.ErrCommunication) {
	log.Printf("erro geral de comunicação: %v", err)
}
```

---

## Métodos do `MessageBuilder`

| Método | Parâmetro | Descrição |
|---|---|---|
| `.Text(s)` | `string` | Adiciona texto codificando caracteres acentuados |
| `.Color(c)` | `Color` | Altera a cor/fundo/sombra dos caracteres subsequentes |
| `.Font(f)` | `Font` | Define tipo e tamanho de fonte (`Font1` a `Font3ExpandedDouble`) |
| `.Cursor(c)` | `Cursor` | Define posicionamento e modo de linha |
| `.Speed(s)` | `Speed` | Define velocidade de rolagem (`Speed1` a `Speed4`) |
| `.Effect(e)` | `Effect` | Insere efeito especial ou transição |
| `.Graphic(g)` | `PreRecordedGraphic` | Insere gráfico pré-gravado de fábrica |
| `.GraphicRaw(code)` | `byte` | Insere código de gráfico customizado |
| `.Pause(times...)` | `...int` | Insere pausa estática (~2s por ciclo; padrão 1) |
| `.Blink()` | - | Insere efeito pisca (3x) |
| `.Clock(times...)` | `...int` | Exibe relógio (~3s por comando; padrão 1) |
| `.Calendar(times...)` | `...int` | Exibe calendário (~3s por comando; padrão 1) |
| `.Raw(data...)` | `...byte` | Insere bytes brutos no buffer |
| `.Clear()` | - | Limpa o buffer interno |
| `.Len()` | `-> int` | Retorna tamanho atual do buffer em bytes |
| `.Build()` | `-> []byte` | Retorna cópia do payload compilado |

---

## Documentação Adicional

- [Arquitetura e Fluxos](docs/architecture.md): diagramas Mermaid de componentes, sequência de envio/ACK e estrutura binária do protocolo.
- [Referência da API](docs/api.md): catálogo completo de constantes, enums, funções, métodos e erros sentinela.
- [Guia para Agentes](AGENTS.md): convenções do repositório e comandos de verificação.

---

## Desenvolvimento e Testes

### Testes Unitários

```bash
# Executar testes unitários
go test -v ./...

# Análise estática
go vet ./...

# Verificar cross-compile Linux
GOOS=linux GOARCH=amd64 go build ./...
```

### Validação Prática com Emulador

Para testar a biblioteca sem hardware físico, recomenda-se utilizar o emulador oficial:
[`emulador-letreiro-led-spider`](https://github.com/jbarros-gfvc/emulador-letreiro-led-spider).

Com o emulador em execução (padrão `0.0.0.0:5000`), execute a suíte de integração protegida pela build tag `emulator`:

```bash
go test -v -tags=emulator -run TestEmulator .
```

Variáveis de ambiente opcionais para a suíte do emulador (`emulator_test.go`):

| Variável | Padrão | Descrição |
|---|---|---|
| `SPIDER_EMULATOR_HOST` | `127.0.0.1` | Endereço do emulador TCP |
| `SPIDER_EMULATOR_PORT` | `5000` | Porta TCP do emulador |
| `SPIDER_EMULATOR_DEST` | `1` | Endereço de destino do painel (`1` a `32`) |
| `SPIDER_EMULATOR_DELAY_MS` | `1500` | Intervalo em ms entre mensagens para visualização |

---

## Licença

Distribuído sob a licença MIT. Consulte [LICENSE](LICENSE) para mais informações.
