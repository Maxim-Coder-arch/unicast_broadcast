package discovery

import (
	"context"
	"net"
	"strconv"
	"testing"
	"time"
)

func TestParseOffer(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		want    string
		wantOK  bool
	}{
		{name: "обычное имя", payload: "OFFER|Alpha", want: "Alpha", wantOK: true},
		{name: "имя с пробелом", payload: "OFFER|Printer Office", want: "Printer Office", wantOK: true},
		{name: "пустое имя", payload: "OFFER|", wantOK: false},
		{name: "другой протокол", payload: "DISCOVER", wantOK: false},
		{name: "ответ без разделителя", payload: "OFFER", wantOK: false},
		{name: "пустая датаграмма", payload: "", wantOK: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			name, ok := ParseOffer([]byte(test.payload))
			if ok != test.wantOK {
				t.Fatalf("ParseOffer(%q) ok = %v, ожидалось %v", test.payload, ok, test.wantOK)
			}
			if name != test.want {
				t.Errorf("ParseOffer(%q) = %q, ожидалось %q", test.payload, name, test.want)
			}
		})
	}
}

func TestIsDiscover(t *testing.T) {
	if !IsDiscover([]byte(DiscoverMessage)) {
		t.Error("IsDiscover не распознал запрос DISCOVER")
	}
	if IsDiscover([]byte("DISCOVER ")) {
		t.Error("IsDiscover принял датаграмму с лишним пробелом")
	}
	if IsDiscover(Offer("Alpha")) {
		t.Error("IsDiscover принял ответ OFFER")
	}
}

func TestServerAnswersDiscover(t *testing.T) {
	server, err := NewServer("Alpha", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("NewServer(): %v", err)
	}
	defer server.Close()

	requests := make(chan string, 4)
	server.OnRequest = func(addr *net.UDPAddr) {
		requests <- addr.String()
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		if err := server.Serve(ctx); err != nil {
			t.Errorf("Serve(): %v", err)
		}
	}()

	client, err := NewClient(server.LocalAddr().String())
	if err != nil {
		t.Fatalf("NewClient(): %v", err)
	}
	defer client.Close()
	client.Timeout = 700 * time.Millisecond
	client.Retries = 2
	client.Interval = 200 * time.Millisecond

	devices, err := client.Discover(ctx)
	if err != nil {
		t.Fatalf("Discover(): %v", err)
	}
	if len(devices) != 1 {
		t.Fatalf("найдено %d устройств, ожидалось 1: %+v", len(devices), devices)
	}
	if devices[0].Name != "Alpha" {
		t.Errorf("имя устройства = %q, ожидалось Alpha", devices[0].Name)
	}
	if devices[0].IP != "127.0.0.1" {
		t.Errorf("адрес устройства = %q, ожидался 127.0.0.1", devices[0].IP)
	}

	select {
	case addr := <-requests:
		if addr == "" {
			t.Error("сервер вернул пустой адрес клиента")
		}
	case <-time.After(time.Second):
		t.Error("сервер не зафиксировал запрос DISCOVER")
	}
}

func TestServerIgnoresForeignDatagrams(t *testing.T) {
	server, err := NewServer("Beta", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("NewServer(): %v", err)
	}
	defer server.Close()

	ignored := make(chan string, 4)
	server.OnIgnored = func(addr *net.UDPAddr, payload []byte) {
		ignored <- string(payload)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		if err := server.Serve(ctx); err != nil {
			t.Errorf("Serve(): %v", err)
		}
	}()

	client, err := NewClient(server.LocalAddr().String())
	if err != nil {
		t.Fatalf("NewClient(): %v", err)
	}
	defer client.Close()
	client.Timeout = 400 * time.Millisecond
	client.Retries = 1

	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero, Port: 0})
	if err != nil {
		t.Fatalf("ListenUDP(): %v", err)
	}
	defer conn.Close()
	if _, err := conn.WriteToUDP([]byte("HELLO"), server.LocalAddr()); err != nil {
		t.Fatalf("WriteToUDP(): %v", err)
	}

	select {
	case payload := <-ignored:
		if payload != "HELLO" {
			t.Errorf("сервер зафиксировал %q, ожидалось HELLO", payload)
		}
	case <-time.After(time.Second):
		t.Fatal("сервер не зафиксировал постороннюю датаграмму")
	}

	devices, err := client.Discover(ctx)
	if err != nil {
		t.Fatalf("Discover(): %v", err)
	}
	if len(devices) != 1 || devices[0].Name != "Beta" {
		t.Fatalf("после посторонней датаграммы найдено %+v", devices)
	}
}

func TestClientWithoutServers(t *testing.T) {
	client, err := NewClient("127.0.0.1:9")
	if err != nil {
		t.Fatalf("NewClient(): %v", err)
	}
	defer client.Close()
	client.Timeout = 300 * time.Millisecond
	client.Retries = 2
	client.Interval = 100 * time.Millisecond

	devices, err := client.Discover(context.Background())
	if err != nil {
		t.Fatalf("Discover(): %v", err)
	}
	if len(devices) != 0 {
		t.Fatalf("без серверов найдено %+v", devices)
	}
}

func TestClientFindsSeveralServersOnSameHost(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	first, err := NewServer("Alpha", ":0")
	if err != nil {
		t.Fatalf("NewServer(Alpha): %v", err)
	}
	defer first.Close()

	port := first.LocalAddr().Port
	second, err := NewServer("Beta", net.JoinHostPort("", strconv.Itoa(port)))
	if err != nil {
		t.Skipf("второй сервер на том же порту недоступен в этой системе: %v", err)
	}
	defer second.Close()

	for _, server := range []*Server{first, second} {
		server := server
		go func() {
			if err := server.Serve(ctx); err != nil {
				t.Errorf("Serve(%s): %v", server.Name(), err)
			}
		}()
	}

	client, err := NewClient(net.JoinHostPort("127.255.255.255", strconv.Itoa(port)))
	if err != nil {
		t.Fatalf("NewClient(): %v", err)
	}
	defer client.Close()
	client.Timeout = 700 * time.Millisecond
	client.Retries = 2
	client.Interval = 200 * time.Millisecond

	devices, err := client.Discover(ctx)
	if err != nil {
		t.Fatalf("Discover(): %v", err)
	}
	if len(devices) != 2 {
		t.Fatalf("найдено %d устройств, ожидалось 2: %+v", len(devices), devices)
	}
	names := []string{devices[0].Name, devices[1].Name}
	if names[0] != "Alpha" || names[1] != "Beta" {
		t.Errorf("имена устройств = %v, ожидались [Alpha Beta]", names)
	}
	for _, device := range devices {
		if device.IP != "127.0.0.1" {
			t.Errorf("адрес устройства = %q, ожидался 127.0.0.1", device.IP)
		}
	}
}

func TestClientSendsSeveralRequests(t *testing.T) {
	server, err := NewServer("Gamma", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("NewServer(): %v", err)
	}
	defer server.Close()

	requests := make(chan struct{}, 8)
	server.OnRequest = func(addr *net.UDPAddr) {
		requests <- struct{}{}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		if err := server.Serve(ctx); err != nil {
			t.Errorf("Serve(): %v", err)
		}
	}()

	client, err := NewClient(server.LocalAddr().String())
	if err != nil {
		t.Fatalf("NewClient(): %v", err)
	}
	defer client.Close()
	client.Timeout = 700 * time.Millisecond
	client.Retries = 3
	client.Interval = 100 * time.Millisecond

	if _, err := client.Discover(ctx); err != nil {
		t.Fatalf("Discover(): %v", err)
	}

	count := 0
	for {
		select {
		case <-requests:
			count++
			continue
		case <-time.After(200 * time.Millisecond):
		}
		break
	}
	if count != 3 {
		t.Fatalf("сервер получил %d запросов, ожидалось 3", count)
	}
}
