package broadcast

import (
	"errors"
	"net"
	"testing"
	"time"
)

func TestSenderReceiver(t *testing.T) {
	receiver, err := NewReceiver("127.0.0.1:0", false)
	if err != nil {
		t.Fatalf("NewReceiver(): %v", err)
	}
	defer receiver.Close()

	sender, err := NewSender(true)
	if err != nil {
		t.Fatalf("NewSender(): %v", err)
	}
	defer sender.Close()

	address := receiver.LocalAddr().String()
	messages := []string{"первое", "второе", "третье"}
	for _, message := range messages {
		if err := sender.Send([]byte(message), address); err != nil {
			t.Fatalf("Send(%q): %v", message, err)
		}
	}

	for _, expected := range messages {
		if err := receiver.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
			t.Fatalf("SetReadDeadline(): %v", err)
		}
		payload, addr, err := receiver.Receive()
		if err != nil {
			t.Fatalf("Receive(): %v", err)
		}
		if string(payload) != expected {
			t.Errorf("получено %q, ожидалось %q", payload, expected)
		}
		if !addr.IP.IsLoopback() {
			t.Errorf("адрес отправителя %s не является loopback", addr)
		}
	}
}

func TestReceiverReadTimeout(t *testing.T) {
	receiver, err := NewReceiver("127.0.0.1:0", true)
	if err != nil {
		t.Fatalf("NewReceiver(): %v", err)
	}
	defer receiver.Close()

	if err := receiver.SetReadDeadline(time.Now().Add(50 * time.Millisecond)); err != nil {
		t.Fatalf("SetReadDeadline(): %v", err)
	}
	if _, _, err := receiver.Receive(); err == nil {
		t.Fatal("Receive() не вернул ошибку по истечении таймаута")
	} else {
		var netErr net.Error
		if !errors.As(err, &netErr) || !netErr.Timeout() {
			t.Fatalf("ожидалась ошибка таймаута, получено: %v", err)
		}
	}
}

func TestSenderLocalAddr(t *testing.T) {
	sender, err := NewSender(false)
	if err != nil {
		t.Fatalf("NewSender(): %v", err)
	}
	defer sender.Close()

	addr := sender.LocalAddr()
	if addr == nil || addr.Port == 0 {
		t.Fatalf("некорректный локальный адрес отправителя: %v", addr)
	}
}
