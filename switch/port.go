package netswitch

import "github.com/songgao/water"

// port represents one TAP interface attached to the switch.
// Reading from iface yields raw Ethernet frames the kernel sent out on that
// interface; writing to iface injects frames into the kernel as if they
// arrived on that interface.
type port struct {
	id    int
	name  string
	iface *water.Interface
}

func newPort(iface *water.Interface, id int) *port {
	return &port{id: id, name: iface.Name(), iface: iface}
}

func (p *port) readFrame(buf []byte) ([]byte, error) {
	n, err := p.iface.Read(buf)
	if err != nil {
		return nil, err
	}
	return buf[:n], nil
}

func (p *port) writeFrame(frame []byte) error {
	_, err := p.iface.Write(frame)
	return err
}
