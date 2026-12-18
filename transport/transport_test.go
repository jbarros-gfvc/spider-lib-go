package transport

import (
	"bytes"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/jbarros-gfvc/spider-lib-go/protocol"
)

func TestStreamTransport(t *testing.T) {
	var buf bytes.Buffer
	tr := NewStreamTransport(&buf)

	if err := tr.Send([]byte{0x01, 0x02, 0x03}); err != nil {
		t.Fatalf("Send() erro: %v", err)
	}
	got, err := tr.Receive(3, time.Second)
	if err != nil {
		t.Fatalf("Receive() erro: %v", err)
	}
	if !bytes.Equal(got, []byte{0x01, 0x02, 0x03}) {
		t.Fatalf("Receive() = %X, esperado 010203", got)
	}

	if _, err := tr.Receive(1, time.Second); !errors.Is(err, ErrTimeout) {
		t.Fatalf("esperado ErrTimeout em EOF, obtido: %v", err)
	}
}

func TestSendFrame_RetryOnNAKAndTimeout(t *testing.T) {
	frame, err := protocol.BuildFrame(1, protocol.CmdQuickMessage, []byte{0x30, 'O', 'K'})
	if err != nil {
		t.Fatalf("BuildFrame() falhou: %v", err)
	}

	t.Run("NAK retry", func(t *testing.T) {
		mock := NewMockTransport()
		mock.ShouldFail = true
		err := SendFrame(mock, frame, time.Second, 1)
		if !errors.Is(err, ErrNAK) || !errors.Is(err, ErrCommunication) {
			t.Fatalf("esperado ErrNAK/ErrCommunication, obtido: %v", err)
		}
		if got := len(mock.SentData()); got != 2 {
			t.Fatalf("tentativas = %d, esperado 2", got)
		}
	})

	t.Run("Timeout retry", func(t *testing.T) {
		mock := NewMockTransport()
		mock.SimulateTimeout = true
		err := SendFrame(mock, frame, time.Second, 1)
		if !errors.Is(err, ErrTimeout) || !errors.Is(err, ErrCommunication) {
			t.Fatalf("esperado ErrTimeout/ErrCommunication, obtido: %v", err)
		}
		if got := len(mock.SentData()); got != 2 {
			t.Fatalf("tentativas = %d, esperado 2", got)
		}
	})
}

func TestTCPTransport_Loopback(t *testing.T) {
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
		dest, cmd, payload, err := protocol.ParseFrame(buf[:n])
		if err != nil {
			serverErr <- err
			return
		}
		if dest != 5 || cmd != protocol.CmdQuickMessage || string(payload[1:]) != "TCP OK" {
			serverErr <- errors.New("frame recebido no servidor TCP não confere")
			return
		}
		_, err = conn.Write([]byte{protocol.ACK})
		serverErr <- err
	}()

	addr := ln.Addr().(*net.TCPAddr)
	tr := NewTCPTransport("127.0.0.1", addr.Port, 2*time.Second)
	defer tr.Close()

	frame, err := protocol.BuildQuickMessageTextFrame(5, "TCP OK", 5)
	if err != nil {
		t.Fatalf("BuildQuickMessageTextFrame() falhou: %v", err)
	}
	if err := SendFrame(tr, frame, 2*time.Second, 1); err != nil {
		t.Fatalf("SendFrame via TCP falhou: %v", err)
	}
	if err := <-serverErr; err != nil {
		t.Fatalf("erro no servidor TCP loopback: %v", err)
	}
}
