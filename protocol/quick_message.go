package protocol

import "fmt"

const (
	quickMessagePermanentByte byte = 0x30
	quickMessageMaxDuration        = 0xFF - 0x30 // 207 segundos
)

// FormatQuickMessagePayload formata o payload de uma mensagem rápida (CMD 0x82)
// a partir de bytes já codificados.
//
// Regras de durationSeconds:
//   - <= 0: mensagem permanente (byte 0x30)
//   - 1 a 207: temporizada (~1s por incremento acima de 0x30; valores > 207 são limitados a 0xFF)
//
// O payload final (1 byte de duração + conteúdo) não pode exceder MaxPayloadSize (240 bytes).
func FormatQuickMessagePayload(content []byte, durationSeconds int) ([]byte, error) {
	durationByte := quickMessagePermanentByte
	if durationSeconds > 0 {
		if durationSeconds >= quickMessageMaxDuration {
			durationByte = 0xFF
		} else {
			durationByte = quickMessagePermanentByte + byte(durationSeconds)
		}
	}

	totalLen := 1 + len(content)
	if totalLen > MaxPayloadSize {
		return nil, fmt.Errorf("%w: payload da QuickMessage tem %d bytes (máximo %d)", ErrPayloadTooLarge, totalLen, MaxPayloadSize)
	}

	payload := make([]byte, totalLen)
	payload[0] = durationByte
	copy(payload[1:], content)
	return payload, nil
}

// FormatQuickMessageTextPayload codifica text com EncodeText e formata o payload
// de QuickMessage com a duração especificada.
func FormatQuickMessageTextPayload(text string, durationSeconds int) ([]byte, error) {
	return FormatQuickMessagePayload(EncodeText(text), durationSeconds)
}

// BuildQuickMessageFrame gera um quadro completo para CMD 0x82 (QuickMessage)
// a partir de conteúdo em bytes já codificados.
func BuildQuickMessageFrame(dest byte, content []byte, durationSeconds int) ([]byte, error) {
	payload, err := FormatQuickMessagePayload(content, durationSeconds)
	if err != nil {
		return nil, err
	}
	return BuildFrame(dest, CmdQuickMessage, payload)
}

// BuildQuickMessageTextFrame codifica text e gera um quadro completo para CMD 0x82 (QuickMessage).
func BuildQuickMessageTextFrame(dest byte, text string, durationSeconds int) ([]byte, error) {
	payload, err := FormatQuickMessageTextPayload(text, durationSeconds)
	if err != nil {
		return nil, err
	}
	return BuildFrame(dest, CmdQuickMessage, payload)
}

// BuildOutQuickMessageFrame gera um quadro completo para CMD 0x83 (OutQuickMessage),
// encerrando a mensagem rápida ativa e restaurando a programação residente do painel.
func BuildOutQuickMessageFrame(dest byte) ([]byte, error) {
	return BuildFrame(dest, CmdOutQuickMessage, nil)
}
