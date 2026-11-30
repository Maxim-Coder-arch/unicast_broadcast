package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"strconv"

	"unicast_broadcast/internal/console"
	"unicast_broadcast/internal/udpnet"
)

func main() {
	console.Setup()

	ip := flag.String("ip", "", "IPv4-адрес компьютера")
	mask := flag.String("mask", "", "маска подсети")
	flag.Parse()

	if *ip != "" || *mask != "" {
		if *ip == "" || *mask == "" {
			fmt.Fprintln(os.Stderr, "флаги -ip и -mask нужно указывать вместе")
			os.Exit(2)
		}
		network, err := udpnet.ParseIPv4Network(*ip, *mask)
		if err != nil {
			fmt.Fprintf(os.Stderr, "не удалось разобрать адрес и маску: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Сеть: %s\n", network.IP)
		fmt.Printf("Широковещательный адрес: %s\n", udpnet.BroadcastAddress(network))
		return
	}

	if err := printInterfaces(); err != nil {
		fmt.Fprintf(os.Stderr, "не удалось получить сетевые интерфейсы: %v\n", err)
		os.Exit(1)
	}
}

func printInterfaces() error {
	interfaces, err := net.Interfaces()
	if err != nil {
		return err
	}

	fmt.Printf("%-24s %-20s %-18s %-18s\n", "Интерфейс", "Адрес", "Сеть", "Broadcast")
	for _, iface := range interfaces {
		addresses, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, address := range addresses {
			ipNet, ok := address.(*net.IPNet)
			if !ok || ipNet.IP.To4() == nil {
				continue
			}
			ones, bits := ipNet.Mask.Size()
			if bits != 32 {
				continue
			}
			mask := net.IPMask(ipNet.Mask)
			network := &net.IPNet{IP: ipNet.IP.To4().Mask(mask), Mask: mask}
			fmt.Printf("%-24s %-20s %-18s %-18s\n",
				iface.Name,
				ipNet.IP.To4().String()+"/"+strconv.Itoa(ones),
				network.IP.String(),
				udpnet.BroadcastAddress(network).String(),
			)
		}
	}

	if broadcast, err := udpnet.PrimaryDirectedBroadcast(); err == nil {
		fmt.Printf("\nОсновной интерфейс: направленный широковещательный адрес %s\n", broadcast)
	}
	return nil
}
