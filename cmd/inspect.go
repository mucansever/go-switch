package cmd

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"

	netswitch "go-switch/switch"
)

func Inspect(args []string) {
	fs := flag.NewFlagSet("inspect", flag.ExitOnError)
	sockFlag := fs.String("sock", netswitch.DefaultSockPath, "Unix socket path of the running switch")
	fs.Parse(args)

	client := &http.Client{
		Transport: &http.Transport{
			Dial: func(_, _ string) (net.Conn, error) {
				return net.Dial("unix", *sockFlag)
			},
		},
	}

	resp, err := client.Get("http://switch/mac-table")
	if err != nil {
		fmt.Fprintf(os.Stderr, "could not reach switch at %s: %v\n", *sockFlag, err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to read response: %v\n", err)
		os.Exit(1)
	}

	var entries []netswitch.MacEntry
	if err := json.Unmarshal(body, &entries); err != nil {
		fmt.Fprintf(os.Stderr, "bad response: %v\n", err)
		os.Exit(1)
	}

	if len(entries) == 0 {
		fmt.Println("MAC table is empty")
		return
	}

	fmt.Printf("%-20s  %s\n", "MAC", "PORT")
	fmt.Println(strings.Repeat("-", 32))
	for _, e := range entries {
		fmt.Printf("%-20s  %s\n", e.MAC, e.Port)
	}
}
