package discovery

import (
	"context"
	"errors"
	"net"
	"time"

	"unicast_broadcast/internal/udpnet"
)

const pollInterval = 250 * time.Millisecond

type Server struct {
	conn      *net.UDPConn
	name      string
	OnRequest func(addr *net.UDPAddr)
	OnIgnored func(addr *net.UDPAddr, payload []byte)
}

func NewServer(name, address string) (*Server, error) {
	conn, err := udpnet.ListenPacket(address, true)
	if err != nil {
		return nil, err
	}
	return &Server{conn: conn, name: name}, nil
}

func (s *Server) Name() string {
	return s.name
}

func (s *Server) LocalAddr() *net.UDPAddr {
	return s.conn.LocalAddr().(*net.UDPAddr)
}

func (s *Server) Serve(ctx context.Context) error {
	buffer := make([]byte, udpnet.MaxDatagramSize)
	for {
		if err := ctx.Err(); err != nil {
			return nil
		}
		if err := s.conn.SetReadDeadline(time.Now().Add(pollInterval)); err != nil {
			return err
		}
		n, addr, err := s.conn.ReadFromUDP(buffer)
		if err != nil {
			var netErr net.Error
			if errors.As(err, &netErr) && netErr.Timeout() {
				continue
			}
			if errors.Is(err, net.ErrClosed) {
				return nil
			}
			return err
		}
		payload := buffer[:n]
		if !IsDiscover(payload) {
			if s.OnIgnored != nil {
				s.OnIgnored(addr, payload)
			}
			continue
		}
		if _, err := s.conn.WriteToUDP(Offer(s.name), addr); err != nil {
			return err
		}
		if s.OnRequest != nil {
			s.OnRequest(addr)
		}
	}
}

func (s *Server) Close() error {
	return s.conn.Close()
}
