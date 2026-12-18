package spider

import (
	"bytes"
	"errors"
	"net"
	"testing"
	"time"
)

func TestMessageBuilder(t *testing.T) {
	b := NewMessageBuilder().
		Cursor(CursorCenter).
		Color(ColorYellow).
		Speed(Speed2).
		Font(Font2).
		Text("AVISO").
		Blink().
		Graphic(GraphicCar)

	got := b.Build()
	want := []byte{
		byte(CursorCenter),
		byte(ColorYellow),
		byte(Speed2),
		byte(Font2),
		'A', 'V', 'I', 'S', 'O',
		byte(EffectBlink),
		byte(GraphicCar),
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("Build() = %X, esperado %X", got, want)
	}
	if b.Len() != len(want) {
		t.Fatalf("Len() = %d, esperado %d", b.Len(), len(want))
	}

	b.Clear().Pause(2).Clock().Calendar(2).GraphicRaw(0xD5).Raw(0xAA, 0xBB)
	wantExtra := []byte{
		byte(EffectPause), byte(EffectPause),
		byte(EffectClock),
		byte(EffectCalendar), byte(EffectCalendar),
		0xD5, 0xAA, 0xBB,
	}
	if !bytes.Equal(b.Build(), wantExtra) {
		t.Fatalf("Build() extra = %X, esperado %X", b.Build(), wantExtra)
	}
}

func TestClientWithMock(t *testing.T) {
	t.Run("SendQuickMessage sucesso", func(t *testing.T) {
		mock := NewMockTransport()
		client := NewClient(mock, WithDefaultDest(1))
		if err := client.SendQuickMessage("TESTE OK", 0); err != nil {
			t.Fatalf("SendQuickMessage() erro: %v", err)
		}
		frames := mock.ReceivedFrames()
		if len(frames) != 1 {
			t.Fatalf("len(frames) = %d, esperado 1", len(frames))
		}
		if frames[0].Dest != 1 || frames[0].Cmd != CmdQuickMessage {
			t.Fatalf("frame inesperado: %+v", frames[0])
		}
		if frames[0].Payload[0] != 0x30 || string(frames[0].Payload[1:]) != "TESTE OK" {
			t.Fatalf("payload inesperado: %X", frames[0].Payload)
		}
	})

	t.Run("CancelQuickMessage sucesso", func(t *testing.T) {
		mock := NewMockTransport()
		client := NewClient(mock, WithDefaultDest(2))
		if err := client.CancelQuickMessage(); err != nil {
			t.Fatalf("CancelQuickMessage() erro: %v", err)
		}
		frames := mock.ReceivedFrames()
		if len(frames) != 1 {
			t.Fatalf("len(frames) = %d, esperado 1", len(frames))
		}
		if frames[0].Dest != 2 || frames[0].Cmd != CmdOutQuickMessage || len(frames[0].Payload) != 0 {
			t.Fatalf("frame inesperado: %+v", frames[0])
		}
	})

	t.Run("SetRelay liga e desliga", func(t *testing.T) {
		mock := NewMockTransport()
		client := NewClient(mock, WithDefaultDest(3))
		if err := client.SetRelay(true); err != nil {
			t.Fatalf("SetRelay(true) erro: %v", err)
		}
		if err := client.SetRelay(false); err != nil {
			t.Fatalf("SetRelay(false) erro: %v", err)
		}
		frames := mock.ReceivedFrames()
		if len(frames) != 2 {
			t.Fatalf("len(frames) = %d, esperado 2", len(frames))
		}
		if !bytes.Equal(frames[0].Payload, []byte{0x31, byte(EffectBeepRelayOn)}) {
			t.Fatalf("payload SetRelay(true) = %X", frames[0].Payload)
		}
		if !bytes.Equal(frames[1].Payload, []byte{0x31, byte(EffectRelayOff)}) {
			t.Fatalf("payload SetRelay(false) = %X", frames[1].Payload)
		}
	})

	t.Run("NAK retry e falha via Client", func(t *testing.T) {
		mock := NewMockTransport()
		mock.ShouldFail = true
		client := NewClient(mock, WithDefaultDest(1))
		err := client.SendQuickMessage("FALHA ESPERADA", 0, WithRetries(1))
		if !errors.Is(err, ErrNAK) || !errors.Is(err, ErrCommunication) {
			t.Fatalf("esperado ErrNAK/ErrCommunication, obtido: %v", err)
		}
		if got := len(mock.SentData()); got != 2 {
			t.Fatalf("tentativas = %d, esperado 2 (1 + 1 retry)", got)
		}
	})
}

func TestNewTCPClient_Loopback(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen() falhou: %v", err)
	}
	defer ln.Close()

	serverErr := make(chan error, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			serverErr <- err
			return
		}
		defer conn.Close()

		buf := make([]byte, 256)
		n, err := conn.Read(buf)
		if err != nil {
			serverErr <- err
			return
		}
		dest, cmd, payload, err := ParseFrame(buf[:n])
		if err != nil {
			serverErr <- err
			return
		}
		if dest != 5 || cmd != CmdQuickMessage || string(payload[1:]) != "TCP OK" {
			serverErr <- errors.New("frame recebido no servidor TCP não confere")
			return
		}
		_, err = conn.Write([]byte{ACK})
		serverErr <- err
	}()

	addr := ln.Addr().(*net.TCPAddr)
	client := NewTCPClient("127.0.0.1", addr.Port, WithDefaultDest(5), WithDefaultTimeout(2*time.Second))
	defer client.Close()

	if err := client.SendQuickMessage("TCP OK", 5); err != nil {
		t.Fatalf("SendQuickMessage via TCP falhou: %v", err)
	}
	if err := <-serverErr; err != nil {
		t.Fatalf("erro no servidor TCP loopback: %v", err)
	}
}
