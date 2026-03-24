// Package netswitch implements a bare-bones Layer 2 switch using Linux TAP devices.
//
// Each TAP interface is a port on the switch. The kernel treats each TAP as a
// real NIC; our process holds the other end of the wire and forwards frames
// between ports based on a learned MAC address table.
//
// Flood behaviour: unknown destination MACs (including broadcast/multicast) are
// sent out every port except the one the frame arrived on, exactly as a real
// switch does.
package netswitch

import (
	"log"
	"sync"

	"github.com/songgao/water"
)

const maxFrameSize = 1500

type Switch struct {
	mu       sync.RWMutex
	macTable map[[6]byte]*port
	ports    []*port

	quit chan struct{}
	wg   sync.WaitGroup
}

func New() *Switch {
	return &Switch{
		macTable: make(map[[6]byte]*port),
		quit:     make(chan struct{}),
	}
}

// opens a TAP interface by name and adds it as a switch port.
// must be called before Start().
func (s *Switch) AddPort(name string) error {
	cfg := water.Config{
		DeviceType: water.TAP,
		PlatformSpecificParams: water.PlatformSpecificParams{
			Name:    name,
			Persist: true, // keep the interface alive after the fd is closed (see: params_linux)
		},
	}
	iface, err := water.New(cfg)
	if err != nil {
		return err
	}
	p := newPort(iface, len(s.ports))
	s.ports = append(s.ports, p)
	log.Printf("port %d: opened TAP interface %s", p.id, p.name)
	return nil
}

// Start begins reading frames from all ports. Non-blocking.
func (s *Switch) Start() {
	for _, p := range s.ports {
		s.wg.Add(1)
		go s.readPort(p)
	}
}

// Stop signals all port goroutines to exit and waits for them.
func (s *Switch) Stop() {
	close(s.quit)
	for _, p := range s.ports {
		p.iface.Close()
	}
	s.wg.Wait()
}

func (s *Switch) readPort(p *port) {
	defer s.wg.Done()
	buf := make([]byte, maxFrameSize)
	for {
		frame, err := p.readFrame(buf)
		if err != nil {
			select {
			case <-s.quit:
			default:
				log.Printf("port %s read error: %v", p.name, err)
			}
			return
		}
		// Copy before forwarding so buf can be reused for the next read.
		out := make([]byte, len(frame))
		copy(out, frame)
		s.forward(p, out)
	}
}

// forward implements L2 switching:
//  1. Learn src MAC -> ingress port.
//  2. Unicast to known dst, or flood to all other ports.
func (s *Switch) forward(ingress *port, frame []byte) {
	if len(frame) < 14 {
		return
	}

	dst := macAddr(frame[0:6])
	src := macAddr(frame[6:12])

	s.mu.Lock()
	s.macTable[src] = ingress
	egress := s.macTable[dst]
	s.mu.Unlock()

	if egress != nil && egress != ingress {
		if err := egress.writeFrame(frame); err != nil {
			log.Printf("unicast %s → %s failed: %v", ingress.name, egress.name, err)
		}
		return
	}

	// Flood
	s.mu.RLock()
	targets := make([]*port, 0, len(s.ports))
	for _, p := range s.ports {
		if p != ingress {
			targets = append(targets, p)
		}
	}
	s.mu.RUnlock()

	for _, p := range targets {
		if err := p.writeFrame(frame); err != nil {
			log.Printf("flood %s → %s failed: %v", ingress.name, p.name, err)
		}
	}
}

func macAddr(b []byte) [6]byte {
	return [6]byte{b[0], b[1], b[2], b[3], b[4], b[5]}
}
