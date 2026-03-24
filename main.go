package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	netswitch "go-switch/switch"
)

func main() {
	portsFlag := flag.String("ports", "tap0,tap1", "comma-separated TAP interface names to use as switch ports")
	flag.Parse()

	sw := netswitch.New()

	for _, name := range strings.Split(*portsFlag, ",") {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if err := sw.AddPort(name); err != nil {
			log.Fatalf("failed to add port %s: %v", name, err)
		}
	}

	sw.Start()
	log.Println("switch running — press Ctrl-C to stop")

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	log.Println("shutting down")
	sw.Stop()
}
