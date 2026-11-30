package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"strconv"
	"time"

	"unicast_broadcast/internal/broadcast"
	"unicast_broadcast/internal/console"
	"unicast_broadcast/internal/udpnet"
)

func main() {
	console.Setup()

	target := flag.String("target", udpnet.LimitedBroadcast, "адрес получателя")
	port := flag.Int("port", 5000, "порт получателя")
	count := flag.Int("count", 5, "количество сообщений")
	interval := flag.Duration("interval", time.Second, "интервал между сообщениями")
	directed := flag.Bool("directed", false, "использовать направленный широковещательный адрес своей подсети")
	broadcastEnabled := flag.Bool("broadcast", true, "разрешить широковещательную отправку (SO_BROADCAST)")
	flag.Parse()

	destination := *target
	if *directed {
		broadcastIP, err := udpnet.PrimaryDirectedBroadcast()
		if err != nil {
			fmt.Fprintf(os.Stderr, "не удалось вычислить направленный широковещательный адрес: %v\n", err)
			os.Exit(1)
		}
		destination = broadcastIP.String()
		fmt.Printf("Направленный широковещательный адрес: %s\n", destination)
	}

	address := net.JoinHostPort(destination, strconv.Itoa(*port))
	sender, err := broadcast.NewSender(*broadcastEnabled)
	if err != nil {
		fmt.Fprintf(os.Stderr, "не удалось открыть сокет отправителя: %v\n", err)
		os.Exit(1)
	}
	defer sender.Close()

	fmt.Printf("Отправка на %s, SO_BROADCAST=%v, локальный порт %d\n", address, *broadcastEnabled, sender.LocalAddr().Port)

	for i := 1; i <= *count; i++ {
		message := fmt.Sprintf("Широковещательное сообщение №%d", i)
		if err := sender.Send([]byte(message), address); err != nil {
			fmt.Fprintf(os.Stderr, "ошибка отправки сообщения №%d на %s: %v\n", i, address, err)
			os.Exit(1)
		}
		fmt.Printf("Отправлено: %s -> %s\n", message, address)
		if i < *count {
			time.Sleep(*interval)
		}
	}
}
