package netswitch

import (
	"encoding/json"
	"net"
	"net/http"
	"os"
)

const DefaultSockPath = "/tmp/go-switch.sock"

// Unix socket HTTP server that exposes the MAC table.
func (s *Switch) ServeMgmt(sockPath string) (stop func(), err error) {
	os.Remove(sockPath)
	ln, err := net.Listen("unix", sockPath)
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/mac-table", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(s.MacTable())
	})

	srv := &http.Server{Handler: mux}
	go srv.Serve(ln)

	return func() { srv.Close() }, nil
}
