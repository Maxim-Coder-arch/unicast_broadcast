package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"strconv"
	"sync/atomic"
	"time"

	"unicast_broadcast/internal/bench"
	"unicast_broadcast/internal/console"
	"unicast_broadcast/internal/udpnet"
)

const defaultBroadcastTarget = udpnet.LimitedBroadcast + ":5000"

func main() {
	console.Setup()

	size := flag.Int("size", 100, "размер сообщения в байтах")
	basePort := flag.Int("base-port", 10000, "начальный порт unicast-отправок")
	broadcastTarget := flag.String("broadcast-target", defaultBroadcastTarget, "адрес broadcast-отправки")
	repeat := flag.Int("repeat", 5, "количество прогонов для усреднения времени")
	broadcastSamples := flag.Int("broadcast-samples", 1000, "сколько broadcast-отправок усреднять при измерении времени")
	listen := flag.Bool("listen", false, "поднять N приёмников на 127.0.0.1 и проверить доставку unicast-датаграмм")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "использование: %s [флаги] N\n", os.Args[0])
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	count, err := strconv.Atoi(flag.Arg(0))
	if err != nil || count < 1 {
		fail("N должно быть целым числом больше нуля")
	}
	if *size < 1 || *size > udpnet.MaxDatagramSize {
		fail("размер сообщения должен быть от 1 до %d байт", udpnet.MaxDatagramSize)
	}
	if *basePort < 1 || *basePort+count-1 > 65535 {
		fail("диапазон портов %d..%d выходит за допустимые значения", *basePort, *basePort+count-1)
	}
	if *repeat < 1 {
		fail("количество прогонов должно быть больше нуля")
	}
	if *broadcastSamples < 1 {
		fail("количество broadcast-отправок для усреднения должно быть больше нуля")
	}

	target, err := net.ResolveUDPAddr("udp4", *broadcastTarget)
	if err != nil {
		fail("некорректный адрес broadcast-отправки %q: %v", *broadcastTarget, err)
	}

	payload := make([]byte, *size)
	for i := range payload {
		payload[i] = 'A'
	}

	conn, err := udpnet.NewSocket(true)
	if err != nil {
		fail("не удалось открыть сокет отправителя: %v", err)
	}
	defer conn.Close()

	var delivered atomic.Int64
	if *listen {
		stopListeners := startListeners(*basePort, count, &delivered)
		defer stopListeners()
	}

	loopback := net.IPv4(127, 0, 0, 1)
	if _, err := bench.Unicast(conn, payload, loopback, *basePort, 1); err != nil {
		fail("прогрев unicast-отправки не удался: %v", err)
	}
	if _, err := bench.Broadcast(conn, payload, target); err != nil {
		fail("прогрев broadcast-отправки не удался: %v", err)
	}

	var unicastResult, broadcastResult bench.Result
	var unicastElapsed, broadcastElapsed time.Duration
	for i := 0; i < *repeat; i++ {
		result, err := bench.Unicast(conn, payload, loopback, *basePort, count)
		if err != nil {
			fail("unicast-отправка не удалась: %v", err)
		}
		unicastResult = result
		unicastElapsed += result.Elapsed

		result, err = bench.BroadcastRepeated(conn, payload, target, *broadcastSamples)
		if err != nil {
			fail("broadcast-отправка не удалась: %v", err)
		}
		broadcastResult = result
		broadcastElapsed += result.Elapsed
	}
	unicastResult.Elapsed = unicastElapsed / time.Duration(*repeat)
	broadcastResult.Elapsed = broadcastElapsed / time.Duration(*repeat)

	fmt.Printf("Сообщение: %d байт, N = %d, прогонов: %d\n", *size, count, *repeat)
	if *listen {
		fmt.Printf("Приёмники на 127.0.0.1:%d..%d запущены\n", *basePort, *basePort+count-1)
	}
	fmt.Printf("Broadcast-адрес: %s, время усреднено по %d отправкам\n\n", target, *broadcastSamples)

	fmt.Printf("%-22s %14s %14s\n", "Параметр", "Unicast", "Broadcast")
	fmt.Printf("%-22s %14d %14d\n", "Вызовов sendto:", unicastResult.Calls, broadcastResult.Calls)
	fmt.Printf("%-22s %14d %14d\n", "Отправлено байт:", unicastResult.Bytes, broadcastResult.Bytes)
	fmt.Printf("%-22s %14.4f %14.4f\n", "Время, мс:", unicastResult.Milliseconds(), broadcastResult.Milliseconds())

	if *listen {
		delivered.Store(0)
		if _, err := bench.Unicast(conn, payload, loopback, *basePort, count); err != nil {
			fail("контрольная unicast-отправка не удалась: %v", err)
		}
		time.Sleep(300 * time.Millisecond)
		fmt.Printf("\nДоставлено unicast-датаграмм: %d из %d\n", delivered.Load(), count)
	}
}

func startListeners(basePort, count int, delivered *atomic.Int64) func() {
	conns := make([]*net.UDPConn, 0, count)
	for i := 0; i < count; i++ {
		conn, err := udpnet.ListenPacket(fmt.Sprintf("127.0.0.1:%d", basePort+i), true)
		if err != nil {
			for _, opened := range conns {
				opened.Close()
			}
			fail("не удалось открыть приёмник на порту %d: %v", basePort+i, err)
		}
		conns = append(conns, conn)
		go func(c *net.UDPConn) {
			buffer := make([]byte, 2048)
			for {
				if _, _, err := c.ReadFromUDP(buffer); err != nil {
					return
				}
				delivered.Add(1)
			}
		}(conn)
	}
	return func() {
		for _, conn := range conns {
			conn.Close()
		}
	}
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
