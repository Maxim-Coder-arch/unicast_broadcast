package bench

import (
	"net"
	"sync/atomic"
	"testing"
	"time"

	"unicast_broadcast/internal/udpnet"
)

type testListener struct {
	conn     *net.UDPConn
	received atomic.Int64
}

func startListeners(t *testing.T, count int) ([]*testListener, int) {
	t.Helper()

	for basePort := 24000; basePort < 40000; basePort += 50 {
		listeners := make([]*testListener, 0, count)
		ok := true
		for i := 0; i < count; i++ {
			conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: basePort + i})
			if err != nil {
				ok = false
				break
			}
			listeners = append(listeners, &testListener{conn: conn})
		}
		if !ok {
			closeListeners(listeners)
			continue
		}
		for _, listener := range listeners {
			go readLoop(listener)
		}
		return listeners, basePort
	}
	t.Fatalf("не удалось занять %d последовательных портов на 127.0.0.1", count)
	return nil, 0
}

func readLoop(listener *testListener) {
	buffer := make([]byte, 2048)
	for {
		if _, _, err := listener.conn.ReadFromUDP(buffer); err != nil {
			return
		}
		listener.received.Add(1)
	}
}

func closeListeners(listeners []*testListener) {
	for _, listener := range listeners {
		listener.conn.Close()
	}
}

func waitForDelivery(t *testing.T, listeners []*testListener, expected int64) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		delivered := true
		for _, listener := range listeners {
			if listener.received.Load() != expected {
				delivered = false
				break
			}
		}
		if delivered {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	for i, listener := range listeners {
		t.Logf("приёмник %d получил %d датаграмм", i, listener.received.Load())
	}
	t.Fatalf("не все приёмники получили по %d датаграмм", expected)
}

func TestUnicastCountsCallsAndBytes(t *testing.T) {
	const count = 4
	listeners, basePort := startListeners(t, count)
	defer closeListeners(listeners)

	conn, err := udpnet.NewSocket(true)
	if err != nil {
		t.Fatalf("NewSocket(): %v", err)
	}
	defer conn.Close()

	payload := make([]byte, 100)
	result, err := Unicast(conn, payload, net.IPv4(127, 0, 0, 1), basePort, count)
	if err != nil {
		t.Fatalf("Unicast(): %v", err)
	}
	if result.Calls != count {
		t.Errorf("вызовов sendto = %d, ожидалось %d", result.Calls, count)
	}
	if result.Bytes != count*len(payload) {
		t.Errorf("отправлено байт = %d, ожидалось %d", result.Bytes, count*len(payload))
	}
	if result.Elapsed < 0 {
		t.Errorf("время выполнения отрицательное: %v", result.Elapsed)
	}
	waitForDelivery(t, listeners, 1)

	manyResult, err := Unicast(conn, payload, net.IPv4(127, 0, 0, 1), basePort, 2000)
	if err != nil {
		t.Fatalf("Unicast(2000): %v", err)
	}
	if manyResult.Elapsed <= 0 {
		t.Errorf("время серии из 2000 отправок не измерено: %v", manyResult.Elapsed)
	}
}

func TestBroadcastCountsOneCall(t *testing.T) {
	listeners, basePort := startListeners(t, 1)
	defer closeListeners(listeners)

	conn, err := udpnet.NewSocket(true)
	if err != nil {
		t.Fatalf("NewSocket(): %v", err)
	}
	defer conn.Close()

	target := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: basePort}
	result, err := Broadcast(conn, make([]byte, 100), target)
	if err != nil {
		t.Fatalf("Broadcast(): %v", err)
	}
	if result.Calls != 1 {
		t.Errorf("вызовов sendto = %d, ожидался 1", result.Calls)
	}
	if result.Bytes != 100 {
		t.Errorf("отправлено байт = %d, ожидалось 100", result.Bytes)
	}
	waitForDelivery(t, listeners, 1)
}

func TestBroadcastRepeatedAveragesTime(t *testing.T) {
	listeners, basePort := startListeners(t, 1)
	defer closeListeners(listeners)

	conn, err := udpnet.NewSocket(true)
	if err != nil {
		t.Fatalf("NewSocket(): %v", err)
	}
	defer conn.Close()

	target := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: basePort}
	result, err := BroadcastRepeated(conn, make([]byte, 100), target, 2000)
	if err != nil {
		t.Fatalf("BroadcastRepeated(): %v", err)
	}
	if result.Calls != 1 {
		t.Errorf("вызовов sendto = %d, ожидался 1", result.Calls)
	}
	if result.Bytes != 100 {
		t.Errorf("отправлено байт = %d, ожидалось 100", result.Bytes)
	}
	if result.Elapsed <= 0 {
		t.Errorf("время выполнения не измерено: %v", result.Elapsed)
	}
}

func TestMilliseconds(t *testing.T) {
	result := Result{Elapsed: 1500 * time.Millisecond}
	if got := result.Milliseconds(); got != 1500 {
		t.Errorf("Milliseconds() = %v, ожидалось 1500", got)
	}
}
