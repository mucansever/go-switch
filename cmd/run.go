package cmd

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	netswitch "go-switch/switch"
)

func Run(args []string) {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	portsFlag := fs.String("ports", "tap0,tap1", "comma-separated TAP interface names to use as switch ports")
	sockFlag := fs.String("sock", netswitch.DefaultSockPath, "Unix socket path for the management API")
	fs.Parse(args)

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

	stop, err := sw.ServeMgmt(*sockFlag)
	if err != nil {
		log.Fatalf("failed to start management server: %v", err)
	}
	defer stop()

	sw.Start()
	log.Printf("switch running (mgmt: %s) — press Ctrl-C to stop", *sockFlag)

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	log.Println("shutting down")
	sw.Stop()
}
