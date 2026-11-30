package discovery

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"sort"
	"time"

	"unicast_broadcast/internal/udpnet"
)

const (
	DefaultTimeout  = 3 * time.Second
	DefaultRetries  = 3
	DefaultInterval = time.Second
)

type Device struct {
	IP   string
	Name string
}

type Client struct {
	Timeout  time.Duration
	Retries  int
	Interval time.Duration

	conn   *net.UDPConn
	target *net.UDPAddr
}

func NewClient(address string) (*Client, error) {
	target, err := net.ResolveUDPAddr("udp4", address)
	if err != nil {
		return nil, err
	}
	conn, err := udpnet.NewSocket(true)
	if err != nil {
		return nil, err
	}
	return &Client{
		Timeout:  DefaultTimeout,
		Retries:  DefaultRetries,
		Interval: DefaultInterval,
		conn:     conn,
		target:   target,
	}, nil
}

func (c *Client) Target() string {
	return c.target.String()
}

func (c *Client) LocalAddr() *net.UDPAddr {
	return c.conn.LocalAddr().(*net.UDPAddr)
}

func (c *Client) Discover(ctx context.Context) ([]Device, error) {
	retries := c.Retries
	if retries < 1 {
		retries = 1
	}
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	interval := c.Interval
	if interval <= 0 {
		interval = DefaultInterval
	}

	deadline := time.Now().Add(timeout)
	if err := c.send(); err != nil {
		return nil, err
	}
	sent := 1
	nextAttempt := time.Now().Add(interval)

	found := make(map[Device]struct{})
	buffer := make([]byte, udpnet.MaxDatagramSize)

	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		now := time.Now()
		if !now.Before(deadline) {
			break
		}
		readUntil := deadline
		if sent < retries && nextAttempt.Before(readUntil) {
			readUntil = nextAttempt
		}
		if err := c.conn.SetReadDeadline(readUntil); err != nil {
			return nil, err
		}
		n, addr, err := c.conn.ReadFromUDP(buffer)
		if err != nil {
			var netErr net.Error
			if !errors.As(err, &netErr) || !netErr.Timeout() {
				return nil, err
			}
		} else if name, ok := ParseOffer(buffer[:n]); ok {
			found[Device{IP: addr.IP.String(), Name: name}] = struct{}{}
		}

		if sent < retries && !time.Now().Before(nextAttempt) {
			if err := c.send(); err != nil {
				return nil, err
			}
			sent++
			nextAttempt = time.Now().Add(interval)
		}
	}

	return sortDevices(found), nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) send() error {
	if _, err := c.conn.WriteToUDP([]byte(DiscoverMessage), c.target); err != nil {
		return fmt.Errorf("не удалось отправить запрос на %s: %w", c.target, err)
	}
	return nil
}

func sortDevices(found map[Device]struct{}) []Device {
	devices := make([]Device, 0, len(found))
	for device := range found {
		devices = append(devices, device)
	}
	sort.Slice(devices, func(i, j int) bool {
		if devices[i].IP == devices[j].IP {
			return devices[i].Name < devices[j].Name
		}
		return lessIP(devices[i].IP, devices[j].IP)
	})
	return devices
}

func lessIP(a, b string) bool {
	ipA := net.ParseIP(a).To4()
	ipB := net.ParseIP(b).To4()
	if ipA == nil || ipB == nil {
		return a < b
	}
	return bytes.Compare(ipA, ipB) < 0
}
