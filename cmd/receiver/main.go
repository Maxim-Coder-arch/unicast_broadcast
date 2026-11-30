package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strconv"

	"unicast_broadcast/internal/broadcast"
	"unicast_broadcast/internal/console"
)

func main() {
	console.Setup()

	port := flag.Int("port", 5000, "порт приёма датаграмм")
	bind := flag.String("bind", "", "адрес привязки, пусто — все интерфейсы")
	reuseAddr := flag.Bool("reuse", true, "разрешить нескольким приёмникам занимать один порт (SO_REUSEADDR)")
	flag.Parse()

	address := net.JoinHostPort(*bind, strconv.Itoa(*port))
	receiver, err := broadcast.NewReceiver(address, *reuseAddr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "не удалось открыть приёмник на %s: %v\n", address, err)
		os.Exit(1)
	}
	defer receiver.Close()

	fmt.Printf("Приёмник ждёт датаграммы на %s...\n", address)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	go func() {
		<-ctx.Done()
		receiver.Close()
	}()

	for {
		payload, addr, err := receiver.Receive()
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return
			}
			fmt.Fprintf(os.Stderr, "ошибка приёма: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Получено от %s: %s\n", addr, payload)
	}
}
