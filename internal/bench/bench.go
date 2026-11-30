package bench

import (
	"net"
	"time"
)

type Result struct {
	Calls   int
	Bytes   int
	Elapsed time.Duration
}

func (r Result) Milliseconds() float64 {
	return float64(r.Elapsed) / float64(time.Millisecond)
}

func Unicast(conn *net.UDPConn, payload []byte, ip net.IP, basePort, count int) (Result, error) {
	result := Result{}
	start := time.Now()
	for i := 0; i < count; i++ {
		target := &net.UDPAddr{IP: ip, Port: basePort + i}
		if _, err := conn.WriteToUDP(payload, target); err != nil {
			return result, err
		}
		result.Calls++
		result.Bytes += len(payload)
	}
	result.Elapsed = time.Since(start)
	return result, nil
}

func Broadcast(conn *net.UDPConn, payload []byte, target *net.UDPAddr) (Result, error) {
	result := Result{}
	start := time.Now()
	if _, err := conn.WriteToUDP(payload, target); err != nil {
		return result, err
	}
	result.Calls = 1
	result.Bytes = len(payload)
	result.Elapsed = time.Since(start)
	return result, nil
}

func BroadcastRepeated(conn *net.UDPConn, payload []byte, target *net.UDPAddr, repeats int) (Result, error) {
	if repeats < 1 {
		repeats = 1
	}
	result := Result{}
	start := time.Now()
	for i := 0; i < repeats; i++ {
		if _, err := conn.WriteToUDP(payload, target); err != nil {
			return result, err
		}
	}
	result.Calls = 1
	result.Bytes = len(payload)
	result.Elapsed = time.Since(start) / time.Duration(repeats)
	return result, nil
}
