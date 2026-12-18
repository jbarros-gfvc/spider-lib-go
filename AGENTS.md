# AGENTS.md

Instruções técnicas para agentes trabalhando no repositório `spider-lib-go`.

## Visão Geral do Projeto

- **Módulo Go:** `github.com/jbarros-gfvc/spider-lib-go` (`go.mod`, Go 1.22+)
- **Pacote raiz:** `spider`
- **Restrição arquitetural principal:** **zero dependências externas** (biblioteca padrão Go pura). Não adicionar dependências em `go.mod` sem aprovação explícita.
- **Referência de protocolo:** paridade funcional com [`spider-lib-python`](https://github.com/jbarros-gfvc/spider-lib-python) e manual oficial do painel LED Spider.

## Estrutura do Repositório

```text
spider-lib-go/
├── doc.go                        # Documentação GoDoc do pacote raiz spider
├── exports.go                    # Re-exportação de tipos, constantes e funções de protocol/ e transport/
├── builder.go                    # MessageBuilder fluente
├── client.go                     # Client de alto nível + ClientOption / SendOption
├── spider_test.go                # Testes do Client, MessageBuilder e integração TCP
├── emulator_test.go              # Testes práticos de integração (//go:build emulator) para o emulador TCP
├── protocol/                     # Pacote protocol (camada binária Spider)
│   ├── protocol.go               # Constantes, enums, AccentMap, EncodeText, CalculateBCC, BuildFrame, ParseFrame
│   ├── quick_message.go          # Payloads e frames de QuickMessage (0x82) e OutQuickMessage (0x83)
│   └── protocol_test.go          # Testes de protocolo e vetores BCC do manual
├── transport/                    # Pacote transport (camada de I/O)
│   ├── transport.go              # Interface Transport, SendFrame (retry/ACK/NAK) e erros sentinela
│   ├── tcp.go                    # TCPTransport (net.Conn)
│   ├── serial.go                 # SerialTransport (camada comum)
│   ├── serial_windows.go         # Backend serial Windows (kernel32.dll via syscall.NewLazyDLL)
│   ├── serial_linux.go           # Backend serial Linux (open + ioctl TCGETS/TCSETS)
│   ├── serial_other.go           # Fallback de compilação para demais sistemas (!windows && !linux)
│   ├── stream.go                 # StreamTransport sobre io.ReadWriter
│   ├── mock.go                   # MockTransport em memória para testes
│   └── transport_test.go         # Testes de Stream, Mock/retry e TCP loopback
├── docs/
│   ├── architecture.md           # Diagramas Mermaid e estrutura do protocolo
│   └── api.md                    # Referência completa da API pública
├── go.mod
├── LICENSE
├── README.md
├── .gitignore
└── .gitattributes
```

> **Organização de pacotes:** segue o padrão idiomático Go (sem diretório `src/`, pois em Go o caminho da pasta compõe o import path). `protocol/` não depende de ninguém; `transport/` importa `protocol/`; a raiz `spider` atua como fachada importando ambos e re-exportando a API completa em `exports.go`.

## Comandos de Verificação

Execute sempre antes de concluir qualquer alteração:

```bash
go test -v ./...
go vet -tags=emulator ./...
```

Para validação prática contra o [`emulador-letreiro-led-spider`](https://github.com/jbarros-gfvc/emulador-letreiro-led-spider) rodando em `127.0.0.1:5000`:

```bash
go test -v -tags=emulator -run TestEmulator .
```

Para validar build tags multiplataforma (`_windows.go`, `_linux.go`, `_other.go`):

```bash
# PowerShell
$env:GOOS="linux"; $env:GOARCH="amd64"; go build ./...
$env:GOOS="darwin"; $env:GOARCH="arm64"; go build ./...

# Bash
GOOS=linux GOARCH=amd64 go build ./...
GOOS=darwin GOARCH=arm64 go build ./...
```

## Convenções de Código e Documentação

- **GoDoc obrigatório:** todos os tipos, constantes, variáveis e funções exportadas devem ter comentário iniciando pelo nome do identificador. Documentar garantias de concorrência (`sync.Mutex`) quando aplicável.
- **Erros sentinela:** usar `errors.Is` com `ErrInvalidDestination`, `ErrPayloadTooLarge`, `ErrInvalidFrame`, `ErrInvalidBCC`, `ErrCommunication`, `ErrTimeout` e `ErrNAK`. Erros de timeout e NAK devem sempre envolver `ErrCommunication`.
- **Protocolo Spider:**
  - BCC cobre `STX` até `ETX` inclusive: `bcc = (bcc ^ b) << 1` (em `byte`).
  - Vetores canônicos do manual (pág. 26) estão em `TestCalculateBCC_ManualVectors` (`0xA6` e `0x4E`) — nunca alterar esses valores.
  - Limites: `dest` em `1..32` (`MaxDestination = 0x20`), `len(payload) <= 240` (`MaxPayloadSize`).
  - QuickMessage: `durationSeconds <= 0` → `0x30`; `1..207` → `0x30 + durationSeconds`; `> 207` → `0xFF`.
- **Documentação:** ao alterar API pública ou fluxos, atualizar `README.md`, `docs/api.md` e `docs/architecture.md` mantendo fidelidade estrita ao código real.
