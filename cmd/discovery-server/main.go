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
)

func main() {
	console.Setup()

	port := flag.Int("port", discovery.DefaultPort, "порт UDP для запросов DISCOVER")
	bind := flag.String("bind", "", "адрес привязки, пусто — все интерфейсы")
	flag.Parse()

	name := flag.Arg(0)
	if name == "" {
		hostname, err := os.Hostname()
		if err != nil {
			fmt.Fprintf(os.Stderr, "не удалось получить имя компьютера: %v\n", err)
			os.Exit(1)
		}
		name = hostname
	}

	address := net.JoinHostPort(*bind, strconv.Itoa(*port))
	server, err := discovery.NewServer(name, address)
	if err != nil {
		fmt.Fprintf(os.Stderr, "не удалось открыть сервер на %s: %v\n", address, err)
		os.Exit(1)
	}
	defer server.Close()

	server.OnRequest = func(addr *net.UDPAddr) {
		fmt.Printf("Запрос DISCOVER от %s, отправлен ответ OFFER|%s\n", addr, name)
	}
	server.OnIgnored = func(addr *net.UDPAddr, payload []byte) {
		fmt.Printf("Пропущена датаграмма от %s: %q\n", addr, payload)
	}

	fmt.Printf("Сервер «%s» ждёт запросы на порту %d...\n", name, *port)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := server.Serve(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "ошибка сервера: %v\n", err)
		os.Exit(1)
	}
}
