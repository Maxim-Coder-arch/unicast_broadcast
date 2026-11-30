package udpnet

import (
	"net"
	"testing"
)

func TestBroadcastAddress(t *testing.T) {
	tests := []struct {
		name      string
		ip        string
		mask      string
		network   string
		broadcast string
	}{
		{
			name:      "класс C",
			ip:        "192.168.1.37",
			mask:      "255.255.255.0",
			network:   "192.168.1.0",
			broadcast: "192.168.1.255",
		},
		{
			name:      "домашняя сеть",
			ip:        "192.168.100.6",
			mask:      "255.255.255.0",
			network:   "192.168.100.0",
			broadcast: "192.168.100.255",
		},
		{
			name:      "маска 20 бит",
			ip:        "172.24.0.1",
			mask:      "255.255.240.0",
			network:   "172.24.0.0",
			broadcast: "172.24.15.255",
		},
		{
			name:      "маска 30 бит",
			ip:        "10.1.2.3",
			mask:      "255.255.255.252",
			network:   "10.1.2.0",
			broadcast: "10.1.2.3",
		},
		{
			name:      "единственный адрес",
			ip:        "10.0.0.5",
			mask:      "255.255.255.255",
			network:   "10.0.0.5",
			broadcast: "10.0.0.5",
		},
		{
			name:      "вся сеть",
			ip:        "0.0.0.0",
			mask:      "0.0.0.0",
			network:   "0.0.0.0",
			broadcast: "255.255.255.255",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			network, err := ParseIPv4Network(test.ip, test.mask)
			if err != nil {
				t.Fatalf("ParseIPv4Network(%q, %q): %v", test.ip, test.mask, err)
			}
			if got := network.IP.String(); got != test.network {
				t.Errorf("адрес сети = %s, ожидался %s", got, test.network)
			}
			if got := BroadcastAddress(network).String(); got != test.broadcast {
				t.Errorf("широковещательный адрес = %s, ожидался %s", got, test.broadcast)
			}
		})
	}
}

func TestParseIPv4NetworkErrors(t *testing.T) {
	tests := []struct {
		name string
		ip   string
		mask string
	}{
		{name: "некорректный адрес", ip: "192.168.1", mask: "255.255.255.0"},
		{name: "IPv6 вместо IPv4", ip: "fe80::1", mask: "255.255.255.0"},
		{name: "некорректная маска", ip: "192.168.1.1", mask: "255.255.0"},
		{name: "IPv6-маска", ip: "192.168.1.1", mask: "ffff::"},
		{name: "пустые значения", ip: "", mask: ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := ParseIPv4Network(test.ip, test.mask); err == nil {
				t.Fatalf("ParseIPv4Network(%q, %q) не вернул ошибку", test.ip, test.mask)
			}
		})
	}
}

func TestLocalNetworks(t *testing.T) {
	networks, err := LocalNetworks()
	if err != nil {
		t.Fatalf("LocalNetworks(): %v", err)
	}
	for _, network := range networks {
		if network.IP.To4() == nil {
			t.Errorf("интерфейс %s: адрес %s не является IPv4", network.Interface, network.IP)
		}
		if network.IP.IsLoopback() {
			t.Errorf("интерфейс %s: в список попало loopback-устройство", network.Interface)
		}
		if ones, bits := network.Network.Mask.Size(); bits != 32 || ones <= 0 || ones >= 32 {
			t.Errorf("интерфейс %s: неожиданная маска %s", network.Interface, network.Network.Mask)
		}
		if broadcast := network.Broadcast(); broadcast.Equal(network.IP) {
			t.Errorf("интерфейс %s: broadcast совпал с адресом узла", network.Interface)
		}
	}
}

func TestListenPacketAndSend(t *testing.T) {
	receiver, err := ListenPacket("127.0.0.1:0", true)
	if err != nil {
		t.Fatalf("ListenPacket(): %v", err)
	}
	defer receiver.Close()

	sender, err := NewSocket(true)
	if err != nil {
		t.Fatalf("NewSocket(): %v", err)
	}
	defer sender.Close()

	payload := []byte("проверка")
	if err := Send(sender, payload, receiver.LocalAddr().String()); err != nil {
		t.Fatalf("Send(): %v", err)
	}

	buffer := make([]byte, MaxDatagramSize)
	n, addr, err := receiver.ReadFromUDP(buffer)
	if err != nil {
		t.Fatalf("ReadFromUDP(): %v", err)
	}
	if string(buffer[:n]) != string(payload) {
		t.Errorf("получено %q, ожидалось %q", buffer[:n], payload)
	}
	if addr.IP.To4() == nil {
		t.Errorf("адрес отправителя %s не является IPv4", addr)
	}
}

func TestListenPacketReuseAddr(t *testing.T) {
	first, err := ListenPacket("127.0.0.1:0", true)
	if err != nil {
		t.Fatalf("ListenPacket(): %v", err)
	}
	defer first.Close()

	address := first.LocalAddr().String()
	second, err := ListenPacket(address, true)
	if err != nil {
		t.Skipf("повторная привязка к %s недоступна в этой системе: %v", address, err)
	}
	defer second.Close()

	if second.LocalAddr().(*net.UDPAddr).Port != first.LocalAddr().(*net.UDPAddr).Port {
		t.Errorf("порты различаются: %d и %d", second.LocalAddr().(*net.UDPAddr).Port, first.LocalAddr().(*net.UDPAddr).Port)
	}
}

func TestSetBroadcastOnSocket(t *testing.T) {
	conn, err := NewSocket(false)
	if err != nil {
		t.Fatalf("NewSocket(): %v", err)
	}
	defer conn.Close()

	if err := SetBroadcast(conn, true); err != nil {
		t.Fatalf("SetBroadcast(true): %v", err)
	}
	if err := SetBroadcast(conn, false); err != nil {
		t.Fatalf("SetBroadcast(false): %v", err)
	}
}
