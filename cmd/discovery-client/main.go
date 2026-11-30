package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strconv"

	"unicast_broadcast/internal/console"
	"unicast_broadcast/internal/discovery"
	"unicast_broadcast/internal/udpnet"
)

func main() {
	console.Setup()

	port := flag.Int("port", discovery.DefaultPort, "порт UDP для запросов DISCOVER")
	target := flag.String("target", udpnet.LimitedBroadcast, "адрес отправки запроса DISCOVER")
	timeout := flag.Duration("timeout", discovery.DefaultTimeout, "сколько ждать ответы")
	retries := flag.Int("retries", discovery.DefaultRetries, "сколько раз отправить запрос")
	interval := flag.Duration("interval", discovery.DefaultInterval, "интервал между отправками")
	directed := flag.Bool("directed", false, "использовать направленный широковещательный адрес своей подсети")
	flag.Parse()

	destination := *target
	if *directed {
		broadcastIP, err := udpnet.PrimaryDirectedBroadcast()
		if err != nil {
			fmt.Fprintf(os.Stderr, "не удалось вычислить направленный широковещательный адрес: %v\n", err)
			os.Exit(1)
		}
		destination = broadcastIP.String()
	}

	address := net.JoinHostPort(destination, strconv.Itoa(*port))
	client, err := discovery.NewClient(address)
	if err != nil {
		fmt.Fprintf(os.Stderr, "не удалось открыть сокет клиента: %v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	client.Timeout = *timeout
	client.Retries = *retries
	client.Interval = *interval

	fmt.Printf("Поиск устройств: запрос DISCOVER на %s, отправок %d, ожидание %s\n", address, *retries, *timeout)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	devices, err := client.Discover(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ошибка поиска: %v\n", err)
		os.Exit(1)
	}

	if len(devices) == 0 {
		fmt.Println("Устройства не найдены")
		return
	}

	fmt.Printf("Найдено устройств: %d\n", len(devices))
	for _, device := range devices {
		fmt.Printf("  %-15s %s\n", device.IP, device.Name)
	}
}
