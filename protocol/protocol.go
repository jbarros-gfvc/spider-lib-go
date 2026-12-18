// Package protocol implementa as constantes, enums, codificação de acentos,
// cálculo de BCC e enquadramento binário do protocolo dos painéis eletrônicos Spider.
package protocol

import (
	"errors"
	"fmt"
)

// Caracteres de controle de transmissão do protocolo Spider.
const (
	SOH byte = 0x01 // Start of Header
	STX byte = 0x02 // Start of Text
	ETX byte = 0x03 // End of Text
	ACK byte = 0x06 // Acknowledge (confirmação positiva)
	NAK byte = 0x15 // Negative Acknowledge (rejeição / erro de transmissão)
)

// Comandos de comunicação (CMD) do protocolo Spider.
const (
	CmdStartSending    byte = 0x02 // Inicia transmissão de arquivo
	CmdStopSending     byte = 0x04 // Finaliza transmissão de arquivo
	CmdSendChar        byte = 0x80 // Bloco do arquivo de comunicação
	CmdQuickMessage    byte = 0x82 // Mensagem rápida (QuickMessage)
	CmdOutQuickMessage byte = 0x83 // Cancela mensagem rápida (OutQuickMessage)
)

// Limites estruturais do protocolo Spider.
const (
	MaxPayloadSize = 240  // Tamanho máximo do payload de um quadro em bytes
	MaxDestination = 0x20 // Endereço máximo de destino (1 a 32 / 0x01 a 0x20)
)

// Erros sentinela da camada de protocolo.
var (
	// ErrInvalidDestination indica endereço de destino fora do intervalo válido (1 a 32).
	ErrInvalidDestination = errors.New("spider: endereço de destino inválido")
	// ErrPayloadTooLarge indica que o payload excede MaxPayloadSize (240 bytes).
	ErrPayloadTooLarge = errors.New("spider: payload excede o tamanho máximo")
	// ErrInvalidFrame indica estrutura de quadro malformada (tamanho, SOH/STX/ETX ou NCHAR).
	ErrInvalidFrame = errors.New("spider: quadro inválido")
	// ErrInvalidBCC indica divergência no byte de verificação BCC do quadro.
	ErrInvalidBCC = errors.New("spider: BCC incorreto")
)

// Speed define a velocidade de rolagem de texto no painel Spider.
type Speed byte

const (
	Speed1 Speed = 0xC1
	Speed2 Speed = 0xC2
	Speed3 Speed = 0xC3
	Speed4 Speed = 0xC4
)

// Cursor define o posicionamento do cursor e o modo de edição das linhas do painel.
type Cursor byte

const (
	CursorTopLine          Cursor = 0xC5 // Edição na linha superior
	CursorBottomLine       Cursor = 0xC6 // Edição na linha inferior
	CursorCenter           Cursor = 0xC7 // Edição centralizada
	CursorFixBottomEditTop Cursor = 0xC8 // Fixa linha inferior e edita superior
	CursorFixTopEditBottom Cursor = 0xC9 // Fixa linha superior e edita inferior
)

// Effect define efeitos especiais, transições e funções de tela do painel Spider.
type Effect byte

const (
	EffectClock          Effect = 0x9A // Relógio (~3 seg)
	EffectCalendar       Effect = 0x9B // Calendário (~3 seg)
	EffectPause          Effect = 0x9C // Pausa (~2 seg)
	EffectBlink          Effect = 0x9D // Pisca (3x)
	EffectOverlay        Effect = 0x9E // Superposição
	EffectRollUp         Effect = 0x9F // Roda para cima
	EffectRollDown       Effect = 0xA0 // Roda para baixo
	EffectOpenRight      Effect = 0xA1 // Abre à direita
	EffectBeepRelayOn    Effect = 0xA2 // Beep / Ativa relé
	EffectLines          Effect = 0xA3 // Linhas
	EffectPoints         Effect = 0xA4 // Pontos
	EffectOpenWindow     Effect = 0xA5 // Abre janela
	EffectCloseWindow    Effect = 0xA6 // Fecha tela
	EffectPacman         Effect = 0xA7 // Packman
	EffectTurtle         Effect = 0xA8 // Tartaruga
	EffectGuillotine     Effect = 0xA9 // Guilhotina
	EffectRotate         Effect = 0xAA // Rotação (2 voltas no eixo vertical)
	EffectLetterByLetter Effect = 0xAB // Letra a letra
	EffectZoom           Effect = 0xAC // Amplia / reduz
	EffectTemperature    Effect = 0xAD // Temperatura (sensor opcional)
	EffectCountdown      Effect = 0xAE // Contagem regressiva
	EffectRelayOff       Effect = 0x83 // Desativa relé
)

// Font define o tipo, largura e altura dos caracteres exibidos no painel.
type Font byte

const (
	Font1               Font = 0x00 // 3 colunas básico
	Font1DoubleWidth    Font = 0x01 // 3 colunas dobrado
	Font1Expanded       Font = 0x02 // 3 colunas altura dupla
	Font1ExpandedDouble Font = 0x03 // 3 colunas tela cheia
	Font2               Font = 0x04 // 5 colunas básico
	Font2DoubleWidth    Font = 0x05 // 5 colunas dobrado
	Font2Expanded       Font = 0x06 // 5 colunas altura dupla
	Font2ExpandedDouble Font = 0x07 // 5 colunas tela cheia
	Font3               Font = 0x08 // 7 colunas básico
	Font3DoubleWidth    Font = 0x09 // 7 colunas dobrado
	Font3Expanded       Font = 0x0A // 7 colunas altura dupla
	Font3ExpandedDouble Font = 0x0B // 7 colunas tela cheia
)

// Color define cores dos caracteres, fundos e sombras no padrão RGY do painel.
type Color byte

const (
	ColorGreenDim              Color = 0xAF // Verde fraco
	ColorGreenBright           Color = 0xB0 // Verde forte
	ColorGreenLime             Color = 0xB1 // Verde limão
	ColorYellow                Color = 0xB2 // Amarelo
	ColorAmber                 Color = 0xB3 // Âmbar
	ColorOrange                Color = 0xB4 // Laranja
	ColorRedDim                Color = 0xB5 // Vermelho fraco
	ColorRedBright             Color = 0xB6 // Vermelho forte
	ColorGradient              Color = 0xB7 // Degradê
	ColorRedOnYellow           Color = 0xB8 // Caracter vermelho / fundo amarelo
	ColorRedOnGreen            Color = 0xB9 // Caracter vermelho / fundo verde
	ColorGreenOnRed            Color = 0xBA // Caracter verde / fundo vermelho
	ColorRedOnGreenShadowBlack Color = 0xBB // Caracter verm. / fundo verde / sombra preta
	ColorGreenOnRedShadowBlack Color = 0xBC // Caracter verde / fundo verm. / sombra preta
	ColorRedOnAmberShadowBlack Color = 0xBD // Caracter verm. / fundo âmbar / sombra preta
	ColorRedShadowYellow       Color = 0xBE // Caracter verm. / sombra amarela
	ColorGreenShadowOrange     Color = 0xBF // Caracter verde / sombra laranja
	ColorYellowShadowGreen     Color = 0xC0 // Caracter amarelo / sombra verde
)

// PreRecordedGraphic identifica gráficos pré-gravados de fábrica no painel.
type PreRecordedGraphic byte

const (
	GraphicPhone      PreRecordedGraphic = 0xCA // Telefone
	GraphicHearts     PreRecordedGraphic = 0xCB // Corações
	GraphicHelicopter PreRecordedGraphic = 0xCC // Helicóptero
	GraphicAirplane   PreRecordedGraphic = 0xCD // Avião
	GraphicScooter    PreRecordedGraphic = 0xCE // Lambreta
	GraphicBicycle    PreRecordedGraphic = 0xCF // Bicicleta
	GraphicCar        PreRecordedGraphic = 0xD0 // Carro
	GraphicGlasses    PreRecordedGraphic = 0xD1 // Óculos
	GraphicHouse      PreRecordedGraphic = 0xD2 // Casa
	GraphicKey        PreRecordedGraphic = 0xD3 // Chave
)

// AccentMap mapeia caracteres acentuados Unicode para a tabela proprietária do painel Spider.
var AccentMap = map[rune]byte{
	'Ç': 0x80, 'ç': 0x81,
	'À': 0x82, 'Á': 0x83, 'Â': 0x84, 'Ã': 0x85,
	'É': 0x86, 'Ê': 0x87,
	'Í': 0x88,
	'Ó': 0x89, 'Ô': 0x8A, 'Õ': 0x8B,
	'Ú': 0x8C,
	'à': 0x8D, 'á': 0x8E, 'â': 0x8F, 'ã': 0x90,
	'é': 0x91, 'ê': 0x92,
	'í': 0x93,
	'ó': 0x94, 'ô': 0x95, 'õ': 0x96,
	'ú': 0x97,
	'Ñ': 0x98, 'ñ': 0x99,
}

// Frame representa um quadro decodificado do protocolo Spider.
type Frame struct {
	Dest    byte
	Cmd     byte
	Payload []byte
}

// EncodeText converte uma string UTF-8 para a tabela de bytes do painel Spider.
// Caracteres presentes em AccentMap são mapeados para seu código nativo,
// caracteres ASCII (0x00..0x7F) são preservados e caracteres sem mapeamento
// direto são substituídos por '?' (0x3F).
func EncodeText(text string) []byte {
	out := make([]byte, 0, len(text))
	for _, r := range text {
		if code, ok := AccentMap[r]; ok {
			out = append(out, code)
		} else if r >= 0 && r <= 0x7F {
			out = append(out, byte(r))
		} else {
			out = append(out, '?')
		}
	}
	return out
}

// CalculateBCC calcula o byte de verificação de redundância (BCC) de STX até ETX inclusive.
//
// Fórmula do manual Spider:
//
//	BCC inicial = 0
//	Para cada byte: BCC = ((BCC ^ byte) << 1) & 0xFF
func CalculateBCC(data []byte) byte {
	var bcc byte
	for _, b := range data {
		bcc = (bcc ^ b) << 1
	}
	return bcc
}

// BuildFrame monta um quadro completo do protocolo Spider no formato:
//
//	SOH + STX + DEST + CMD + NCHAR + Payload + ETX + BCC
//
// Retorna ErrInvalidDestination se dest não estiver entre 1 e MaxDestination (32),
// ou ErrPayloadTooLarge se len(payload) exceder MaxPayloadSize (240).
func BuildFrame(dest byte, cmd byte, payload []byte) ([]byte, error) {
	if dest < 0x01 || dest > MaxDestination {
		return nil, fmt.Errorf("%w: %d (deve ser 1 a %d)", ErrInvalidDestination, dest, MaxDestination)
	}
	if len(payload) > MaxPayloadSize {
		return nil, fmt.Errorf("%w: %d bytes (máximo %d)", ErrPayloadTooLarge, len(payload), MaxPayloadSize)
	}

	frame := make([]byte, 0, 7+len(payload))
	frame = append(frame, SOH, STX, dest, cmd, byte(len(payload)))
	frame = append(frame, payload...)
	frame = append(frame, ETX)

	// BCC abrange de STX (índice 1) até ETX inclusive.
	bcc := CalculateBCC(frame[1:])
	frame = append(frame, bcc)
	return frame, nil
}

// ParseFrame valida e extrai (dest, cmd, payload) de um quadro Spider recebido.
//
// Verifica tamanho mínimo, cabeçalho SOH/STX, terminador ETX, correspondência
// de NCHAR e integridade do BCC. Retorna ErrInvalidFrame ou ErrInvalidBCC em caso de falha.
func ParseFrame(frame []byte) (dest byte, cmd byte, payload []byte, err error) {
	if len(frame) < 7 {
		return 0, 0, nil, fmt.Errorf("%w: quadro incompleto (%d bytes)", ErrInvalidFrame, len(frame))
	}
	if frame[0] != SOH || frame[1] != STX {
		return 0, 0, nil, fmt.Errorf("%w: cabeçalho inválido (esperava SOH e STX)", ErrInvalidFrame)
	}
	if frame[len(frame)-2] != ETX {
		return 0, 0, nil, fmt.Errorf("%w: fim de quadro inválido (esperava ETX)", ErrInvalidFrame)
	}

	dest = frame[2]
	cmd = frame[3]
	nchar := int(frame[4])

	if len(frame) != 7+nchar {
		return 0, 0, nil, fmt.Errorf("%w: tamanho do payload não confere (esperado %d, obtido %d)", ErrInvalidFrame, nchar, len(frame)-7)
	}

	expectedBCC := frame[len(frame)-1]
	calculatedBCC := CalculateBCC(frame[1 : len(frame)-1])
	if expectedBCC != calculatedBCC {
		return 0, 0, nil, fmt.Errorf("%w: recebido 0x%02X, esperado 0x%02X", ErrInvalidBCC, expectedBCC, calculatedBCC)
	}

	payload = make([]byte, nchar)
	copy(payload, frame[5:5+nchar])
	return dest, cmd, payload, nil
}
