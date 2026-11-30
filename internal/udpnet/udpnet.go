package udpnet

import (
	"context"
	"errors"
	"fmt"
	"net"
	"syscall"
)

const (
	MaxDatagramSize   = 65507
	LimitedBroadcast  = "255.255.255.255"
	probeTarget       = "8.8.8.8:53"
	networkType       = "udp4"
	invalidAddressMsg = "некорректный IPv4-адрес: %q"
	invalidMaskMsg    = "некорректная маска подсети: %q"
)

type LocalNetwork struct {
	Interface string
	IP        net.IP
	Network   *net.IPNet
}

func (l LocalNetwork) PrefixLength() int {
	ones, _ := l.Network.Mask.Size()
	return ones
}

func (l LocalNetwork) Broadcast() net.IP {
	return BroadcastAddress(l.Network)
}

func ParseIPv4Network(ip, mask string) (*net.IPNet, error) {
	parsedIP := net.ParseIP(ip)
	if parsedIP == nil || parsedIP.To4() == nil {
		return nil, fmt.Errorf(invalidAddressMsg, ip)
	}
	parsedMask := net.ParseIP(mask)
	if parsedMask == nil || parsedMask.To4() == nil {
		return nil, fmt.Errorf(invalidMaskMsg, mask)
	}
	ip4 := parsedIP.To4()
	mask4 := net.IPMask(parsedMask.To4())
	if ones, bits := mask4.Size(); bits != 32 || ones < 0 {
		return nil, fmt.Errorf(invalidMaskMsg, mask)
	}
	return &net.IPNet{IP: ip4.Mask(mask4), Mask: mask4}, nil
}

func BroadcastAddress(network *net.IPNet) net.IP {
	broadcast := make(net.IP, net.IPv4len)
	for i := 0; i < net.IPv4len; i++ {
		broadcast[i] = network.IP[i] | ^network.Mask[i]
	}
	return broadcast
}

func LocalNetworks() ([]LocalNetwork, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	networks := make([]LocalNetwork, 0, len(interfaces))
	for _, iface := range interfaces {
		if iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addresses, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, address := range addresses {
			ipNet, ok := address.(*net.IPNet)
			if !ok {
				continue
			}
			ip4 := ipNet.IP.To4()
			if ip4 == nil {
				continue
			}
			ones, bits := ipNet.Mask.Size()
			if bits != 32 || ones == 32 {
				continue
			}
			mask4 := net.IPMask(ipNet.Mask)
			networks = append(networks, LocalNetwork{
				Interface: iface.Name,
				IP:        ip4,
				Network:   &net.IPNet{IP: ip4.Mask(mask4), Mask: mask4},
			})
		}
	}
	return networks, nil
}

func PrimaryDirectedBroadcast() (net.IP, error) {
	localIP, err := primaryIPv4()
	if err != nil {
		return nil, err
	}
	networks, err := LocalNetworks()
	if err != nil {
		return nil, err
	}
	for _, network := range networks {
		if network.IP.Equal(localIP) {
			return network.Broadcast(), nil
		}
	}
	if len(networks) == 0 {
		return nil, errors.New("не найдено ни одного сетевого интерфейса IPv4")
	}
	return networks[0].Broadcast(), nil
}

func primaryIPv4() (net.IP, error) {
	conn, err := net.Dial(networkType, probeTarget)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	address, ok := conn.LocalAddr().(*net.UDPAddr)
	if !ok {
		return nil, errors.New("не удалось определить локальный адрес")
	}
	ip4 := address.IP.To4()
	if ip4 == nil {
		return nil, errors.New("локальный адрес не является IPv4")
	}
	return ip4, nil
}

func ListenPacket(address string, reuseAddr bool) (*net.UDPConn, error) {
	udpAddress, err := net.ResolveUDPAddr(networkType, address)
	if err != nil {
		return nil, err
	}
	listenConfig := net.ListenConfig{}
	if reuseAddr {
		listenConfig.Control = controlFunc(syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1)
	}
	packetConn, err := listenConfig.ListenPacket(context.Background(), networkType, udpAddress.String())
	if err != nil {
		return nil, err
	}
	conn, ok := packetConn.(*net.UDPConn)
	if !ok {
		packetConn.Close()
		return nil, errors.New("не удалось получить UDP-сокет")
	}
	return conn, nil
}

func NewSocket(broadcast bool) (*net.UDPConn, error) {
	conn, err := net.ListenUDP(networkType, &net.UDPAddr{IP: net.IPv4zero, Port: 0})
	if err != nil {
		return nil, err
	}
	if err := SetBroadcast(conn, broadcast); err != nil {
		conn.Close()
		return nil, err
	}
	return conn, nil
}

func SetBroadcast(conn *net.UDPConn, enabled bool) error {
	return setBoolOption(conn, syscall.SOL_SOCKET, syscall.SO_BROADCAST, enabled)
}

func SetReuseAddr(conn *net.UDPConn, enabled bool) error {
	return setBoolOption(conn, syscall.SOL_SOCKET, syscall.SO_REUSEADDR, enabled)
}

func Send(conn *net.UDPConn, payload []byte, address string) error {
	udpAddress, err := net.ResolveUDPAddr(networkType, address)
	if err != nil {
		return err
	}
	_, err = conn.WriteToUDP(payload, udpAddress)
	return err
}

func controlFunc(level, option, value int) func(network, address string, rawConn syscall.RawConn) error {
	return func(network, address string, rawConn syscall.RawConn) error {
		var sockErr error
		if err := rawConn.Control(func(fd uintptr) {
			sockErr = setSockoptInt(fd, level, option, value)
		}); err != nil {
			return err
		}
		return sockErr
	}
}

func setBoolOption(conn *net.UDPConn, level, option int, enabled bool) error {
	rawConn, err := conn.SyscallConn()
	if err != nil {
		return err
	}
	value := 0
	if enabled {
		value = 1
	}
	var sockErr error
	if err := rawConn.Control(func(fd uintptr) {
		sockErr = setSockoptInt(fd, level, option, value)
	}); err != nil {
		return err
	}
	return sockErr
}
