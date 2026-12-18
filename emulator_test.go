//go:build emulator

package spider

import (
	"os"
	"strconv"
	"testing"
	"time"
)

func emulatorClient(t *testing.T) (*Client, time.Duration) {
	t.Helper()

	host := os.Getenv("SPIDER_EMULATOR_HOST")
	if host == "" {
		host = "127.0.0.1"
	}

	port := 5000
	if raw := os.Getenv("SPIDER_EMULATOR_PORT"); raw != "" {
		p, err := strconv.Atoi(raw)
		if err != nil {
			t.Fatalf("SPIDER_EMULATOR_PORT inválido (%q): %v", raw, err)
		}
		port = p
	}

	dest := byte(1)
	if raw := os.Getenv("SPIDER_EMULATOR_DEST"); raw != "" {
		d, err := strconv.Atoi(raw)
		if err != nil || d < 1 || d > MaxDestination {
			t.Fatalf("SPIDER_EMULATOR_DEST inválido (%q): deve ser 1..32", raw)
		}
		dest = byte(d)
	}

	delay := 1500 * time.Millisecond
	if raw := os.Getenv("SPIDER_EMULATOR_DELAY_MS"); raw != "" {
		ms, err := strconv.Atoi(raw)
		if err != nil || ms < 0 {
			t.Fatalf("SPIDER_EMULATOR_DELAY_MS inválido (%q)", raw)
		}
		delay = time.Duration(ms) * time.Millisecond
	}

	client := NewTCPClient(
		host,
		port,
		WithDefaultDest(dest),
		WithDefaultTimeout(3*time.Second),
		WithDefaultRetries(2),
	)
	if err := client.Connect(); err != nil {
		t.Fatalf("falha ao conectar no emulador em %s:%d: %v", host, port, err)
	}
	t.Cleanup(func() {
		_ = client.Close()
	})
	return client, delay
}

func TestEmulator_SimpleQuickMessage(t *testing.T) {
	client, delay := emulatorClient(t)

	if err := client.SendQuickMessage("ATENÇÃO: TESTE SPIDER GO", 30); err != nil {
		t.Fatalf("SendQuickMessage falhou: %v", err)
	}
	time.Sleep(delay + 30*time.Second)
}

func TestEmulator_FormattedMessageBuilder(t *testing.T) {
	client, delay := emulatorClient(t)

	msg := NewMessageBuilder().
		Cursor(CursorTopLine).
		Font(Font2).
		//Graphic(GraphicCar).
		Color(ColorYellow).
		Text(" BALANÇA 01").
		Cursor(CursorBottomLine).
		Font(Font2DoubleWidth).
		Color(ColorGreenBright).
		Text("38.450 KG").
		Blink().
		Pause(1).
		Clock()

	if err := client.SendQuickMessageBuilder(msg, 30); err != nil {
		t.Fatalf("SendQuickMessageBuilder falhou: %v", err)
	}
	time.Sleep(delay + 30*time.Second)
}

func TestEmulator_ColorsAndEffects(t *testing.T) {
	client, delay := emulatorClient(t)

	msg := NewMessageBuilder().
		Cursor(CursorCenter).
		Speed(Speed2).
		Color(ColorRedBright).
		Text("ALERTA ").
		Color(ColorYellow).
		Text("CORES ").
		Color(ColorGreenBright).
		Text("OK").
		Effect(EffectZoom).
		Pause(1)

	if err := client.SendQuickMessageBuilder(msg, 30); err != nil {
		t.Fatalf("SendQuickMessageBuilder (cores/efeitos) falhou: %v", err)
	}
	time.Sleep(delay + 30*time.Second)
}

func TestEmulator_RelayControl(t *testing.T) {
	client, delay := emulatorClient(t)

	if err := client.SetRelay(true); err != nil {
		t.Fatalf("SetRelay(true) falhou: %v", err)
	}
	time.Sleep(delay / 2)

	if err := client.SetRelay(false); err != nil {
		t.Fatalf("SetRelay(false) falhou: %v", err)
	}
}

func TestEmulator_PermanentAndCancel(t *testing.T) {
	client, delay := emulatorClient(t)

	if err := client.SendQuickMessage("MENSAGEM PERMANENTE", 0); err != nil {
		t.Fatalf("SendQuickMessage permanente falhou: %v", err)
	}
	time.Sleep(delay + 30*time.Second)

	if err := client.CancelQuickMessage(); err != nil {
		t.Fatalf("CancelQuickMessage falhou: %v", err)
	}
}

func TestEmulator_RawFrame(t *testing.T) {
	client, _ := emulatorClient(t)

	payload, err := FormatQuickMessageTextPayload("FRAME BRUTO OK", 30)
	if err != nil {
		t.Fatalf("FormatQuickMessageTextPayload falhou: %v", err)
	}
	if err := client.SendFrame(CmdQuickMessage, payload); err != nil {
		t.Fatalf("SendFrame falhou: %v", err)
	}
}
