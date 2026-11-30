package broadcast

import (
	"net"
	"time"

	"unicast_broadcast/internal/udpnet"
)

type Sender struct {
	conn *net.UDPConn
}

func NewSender(broadcastEnabled bool) (*Sender, error) {
	conn, err := udpnet.NewSocket(broadcastEnabled)
	if err != nil {
		return nil, err
	}
	return &Sender{conn: conn}, nil
}

func (s *Sender) Send(payload []byte, address string) error {
	return udpnet.Send(s.conn, payload, address)
}

func (s *Sender) LocalAddr() *net.UDPAddr {
	return s.conn.LocalAddr().(*net.UDPAddr)
}

func (s *Sender) Close() error {
	return s.conn.Close()
}

type Receiver struct {
	conn *net.UDPConn
}

func NewReceiver(address string, reuseAddr bool) (*Receiver, error) {
	conn, err := udpnet.ListenPacket(address, reuseAddr)
	if err != nil {
		return nil, err
	}
	return &Receiver{conn: conn}, nil
}

func (r *Receiver) Receive() ([]byte, *net.UDPAddr, error) {
	buffer := make([]byte, udpnet.MaxDatagramSize)
	n, addr, err := r.conn.ReadFromUDP(buffer)
	if err != nil {
		return nil, nil, err
	}
	return buffer[:n], addr, nil
}

func (r *Receiver) LocalAddr() *net.UDPAddr {
	return r.conn.LocalAddr().(*net.UDPAddr)
}

func (r *Receiver) SetReadDeadline(deadline time.Time) error {
	return r.conn.SetReadDeadline(deadline)
}

func (r *Receiver) Close() error {
	return r.conn.Close()
}
