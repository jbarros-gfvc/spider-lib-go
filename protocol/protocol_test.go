package protocol

import (
	"bytes"
	"errors"
	"testing"
)

func TestCalculateBCC_ManualVectors(t *testing.T) {
	t.Run("QuickMessage exemplo página 26 do manual", func(t *testing.T) {
		// STX(02) DEST(01) CMD(82) NCHAR(11) QAPR(30) + "Fogo no setor 4 " + ETX(03) -> BCC=0xA6
		data := append([]byte{0x02, 0x01, 0x82, 0x11, 0x30}, []byte("Fogo no setor 4 ")...)
		data = append(data, 0x03)
		if got := CalculateBCC(data); got != 0xA6 {
			t.Fatalf("CalculateBCC() = 0x%02X, esperado 0xA6", got)
		}
	})

	t.Run("OutQuickMessage exemplo página 26 do manual", func(t *testing.T) {
		// STX(02) DEST(01) CMD(83) NCHAR(00) ETX(03) -> BCC=0x4E
		data := []byte{0x02, 0x01, 0x83, 0x00, 0x03}
		if got := CalculateBCC(data); got != 0x4E {
			t.Fatalf("CalculateBCC() = 0x%02X, esperado 0x4E", got)
		}
	})
}

func TestBuildAndParseFrame(t *testing.T) {
	payload := []byte("TESTE 123")
	frame, err := BuildFrame(1, CmdQuickMessage, payload)
	if err != nil {
		t.Fatalf("BuildFrame() erro inesperado: %v", err)
	}

	if frame[0] != SOH || frame[1] != STX || frame[2] != 0x01 || frame[3] != CmdQuickMessage {
		t.Fatalf("cabeçalho inesperado: %X", frame[:4])
	}
	if int(frame[4]) != len(payload) {
		t.Fatalf("NCHAR = %d, esperado %d", frame[4], len(payload))
	}
	if !bytes.Equal(frame[5:5+len(payload)], payload) {
		t.Fatalf("payload divergente: %X", frame[5:5+len(payload)])
	}
	if frame[len(frame)-2] != ETX {
		t.Fatalf("penúltimo byte = 0x%02X, esperado ETX (0x03)", frame[len(frame)-2])
	}

	dest, cmd, extracted, err := ParseFrame(frame)
	if err != nil {
		t.Fatalf("ParseFrame() erro inesperado: %v", err)
	}
	if dest != 1 || cmd != CmdQuickMessage || !bytes.Equal(extracted, payload) {
		t.Fatalf("ParseFrame() = (%d, 0x%02X, %q), esperado (1, 0x%02X, %q)", dest, cmd, extracted, CmdQuickMessage, payload)
	}
}

func TestBuildFrame_ValidationErrors(t *testing.T) {
	if _, err := BuildFrame(0, CmdQuickMessage, nil); !errors.Is(err, ErrInvalidDestination) {
		t.Fatalf("dest=0 deveria retornar ErrInvalidDestination, obtido: %v", err)
	}
	if _, err := BuildFrame(33, CmdQuickMessage, nil); !errors.Is(err, ErrInvalidDestination) {
		t.Fatalf("dest=33 deveria retornar ErrInvalidDestination, obtido: %v", err)
	}

	huge := bytes.Repeat([]byte{'A'}, MaxPayloadSize+1)
	if _, err := BuildFrame(1, CmdQuickMessage, huge); !errors.Is(err, ErrPayloadTooLarge) {
		t.Fatalf("payload 241 bytes deveria retornar ErrPayloadTooLarge, obtido: %v", err)
	}
}

func TestParseFrame_Errors(t *testing.T) {
	valid, err := BuildFrame(1, CmdQuickMessage, []byte("ABC"))
	if err != nil {
		t.Fatalf("BuildFrame() falhou: %v", err)
	}

	corruptBCC := append([]byte(nil), valid...)
	corruptBCC[len(corruptBCC)-1] ^= 0xFF
	if _, _, _, err := ParseFrame(corruptBCC); !errors.Is(err, ErrInvalidBCC) {
		t.Fatalf("BCC corrompido deveria retornar ErrInvalidBCC, obtido: %v", err)
	}

	if _, _, _, err := ParseFrame([]byte{SOH, STX}); !errors.Is(err, ErrInvalidFrame) {
		t.Fatalf("quadro curto deveria retornar ErrInvalidFrame, obtido: %v", err)
	}

	badHeader := append([]byte(nil), valid...)
	badHeader[0] = 0x00
	if _, _, _, err := ParseFrame(badHeader); !errors.Is(err, ErrInvalidFrame) {
		t.Fatalf("cabeçalho inválido deveria retornar ErrInvalidFrame, obtido: %v", err)
	}

	badETX := append([]byte(nil), valid...)
	badETX[len(badETX)-2] = 0x00
	if _, _, _, err := ParseFrame(badETX); !errors.Is(err, ErrInvalidFrame) {
		t.Fatalf("ETX inválido deveria retornar ErrInvalidFrame, obtido: %v", err)
	}
}

func TestEncodeText_AccentsAndFallback(t *testing.T) {
	encoded := EncodeText("Atenção: Açaí, café e maçã! €")
	for _, want := range []byte{0x81, 0x90, 0x93, 0x91} {
		if !bytes.Contains(encoded, []byte{want}) {
			t.Fatalf("byte 0x%02X não encontrado em %X", want, encoded)
		}
	}
	if encoded[len(encoded)-1] != '?' {
		t.Fatalf("caractere sem mapeamento deveria virar '?', obtido 0x%02X", encoded[len(encoded)-1])
	}
}

func TestQuickMessagePayload(t *testing.T) {
	perm, err := FormatQuickMessageTextPayload("OLA", 0)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if perm[0] != 0x30 || string(perm[1:]) != "OLA" {
		t.Fatalf("permanente inválido: %X", perm)
	}

	timed, err := FormatQuickMessageTextPayload("OLA", 10)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if timed[0] != 0x30+10 {
		t.Fatalf("duração 10s = 0x%02X, esperado 0x%02X", timed[0], 0x30+10)
	}

	clamped, err := FormatQuickMessageTextPayload("OLA", 300)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if clamped[0] != 0xFF {
		t.Fatalf("duração clamp = 0x%02X, esperado 0xFF", clamped[0])
	}

	oversized := bytes.Repeat([]byte{'X'}, MaxPayloadSize)
	if _, err := FormatQuickMessagePayload(oversized, 1); !errors.Is(err, ErrPayloadTooLarge) {
		t.Fatalf("esperado ErrPayloadTooLarge, obtido: %v", err)
	}
}
