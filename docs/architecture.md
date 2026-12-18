# Arquitetura — `spider-lib-go`

## Visão Macro

`spider-lib-go` organiza a comunicação com painéis eletrônicos Spider em três pacotes sem dependências externas e sem ciclos de importação:

1. **Fachada Raiz (`package spider` — `client.go`, `builder.go`, `exports.go`):** cliente de alto nível (`Client`), construtor fluente (`MessageBuilder`) e re-exportações completas para importação única.
2. **Protocolo (`package protocol` — `protocol/`):** constantes, enums, codificação de acentos (`EncodeText`), cálculo/validação de BCC (`CalculateBCC`), enquadramento (`BuildFrame` / `ParseFrame`) e utilitários de `QuickMessage`.
3. **Transporte (`package transport` — `transport/`):** interface `Transport`, orquestração de envio com retry/ACK/NAK (`SendFrame`), erros sentinela e implementações (`TCPTransport`, `SerialTransport` com build tags por SO, `StreamTransport` e `MockTransport`).

---

## Diagrama de Componentes

```mermaid
flowchart TD
    App["Aplicação Go"] --> Spider["package spider (raiz)"]
    Spider --> Client["Client (client.go)"]
    Spider --> Builder["MessageBuilder (builder.go)"]
    Spider --> Exports["Re-exports (exports.go)"]

    Builder --> Proto["package protocol (protocol/)"]
    Client --> Proto
    Client --> Trans["package transport (transport/)"]
    Trans --> Proto

    Trans --> TCP["TCPTransport (tcp.go)"]
    Trans --> Serial["SerialTransport (serial.go)"]
    Trans --> Stream["StreamTransport (stream.go)"]
    Trans --> Mock["MockTransport (mock.go)"]

    Serial --> Win["serial_windows.go (kernel32.dll)"]
    Serial --> Lin["serial_linux.go (ioctl termios)"]
    Serial --> Oth["serial_other.go (fallback)"]
```

---

## Fluxo de Envio com Retentativa (`SendFrame`)

```mermaid
sequenceDiagram
    participant App as Aplicação
    participant C as Client
    participant SF as SendFrame
    participant T as Transport
    participant P as Painel Spider

    App->>C: SendQuickMessage("ALERTA", 5)
    C->>C: EncodeText + FormatQuickMessagePayload + BuildFrame
    C->>SF: SendFrame(transport, frame, timeout, retries)

    alt Transporte desconectado
        SF->>T: Connect()
        T-->>SF: nil
    end

    loop attempt = 0 .. retries
        SF->>T: Send(frame)
        T->>P: SOH STX DEST CMD NCHAR PAYLOAD ETX BCC
        SF->>T: Receive(1, timeout)
        alt Painel responde ACK (0x06)
            P-->>T: 0x06
            T-->>SF: [0x06]
            SF-->>C: nil
            C-->>App: nil
        else Painel responde NAK (0x15) ou Timeout
            P-->>T: 0x15 / sem resposta
            T-->>SF: ErrNAK / ErrTimeout
            Note over SF: Aguarda 100ms e tenta novamente se attempt < retries
        end
    end
```

---

## Estrutura Binária do Quadro Spider

```text
+-----+-----+------+-----+-------+-----------------+-----+-----+
| SOH | STX | DEST | CMD | NCHAR |     PAYLOAD     | ETX | BCC |
| 0x01| 0x02| 1..32| 1 B | 0..240|   0..240 bytes  | 0x03| 1 B |
+-----+-----+------+-----+-------+-----------------+-----+-----+
      |<-------------- Área coberta pelo BCC ------------>|
```

- **BCC:** inicializado em `0x00`; para cada byte de `STX` até `ETX` inclusive, `bcc = (bcc ^ b) << 1` (em `uint8`/`byte`).
- **QuickMessage (`CMD = 0x82`):** primeiro byte do payload é `QAPR` (`0x30` permanente; `0x30 + segundos` temporizado até o teto `0xFF` = 207s), seguido por até 239 bytes de conteúdo.
- **OutQuickMessage (`CMD = 0x83`):** payload vazio (`NCHAR = 0x00`).

---

## Matriz de Transportes e Concorrência

| Transporte | Mecanismo | Plataformas | Concorrência |
|---|---|---|---|
| `TCPTransport` | `net.DialTimeout` + `net.Conn` | Todas | Protegido por `sync.Mutex` |
| `SerialTransport` | `kernel32.dll` (Win) / `ioctl TCGETS/TCSETS` (Linux) | Windows e Linux | Protegido por `sync.Mutex` |
| `StreamTransport` | Qualquer `io.ReadWriter` (+ `io.Closer` opcional) | Todas | Protegido por `sync.Mutex` |
| `MockTransport` | Buffers em memória + `ParseFrame` | Todas | Protegido por `sync.Mutex` |

> `MessageBuilder` não usa mutex interno e não deve ser compartilhado concorrentemente entre goroutines sem sincronização externa.
