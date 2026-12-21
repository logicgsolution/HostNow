package server

import (
	"net"
	"sync/atomic"
)

// Count guest socket bytes including HTTP headers and upgraded WebSocket
// frames. LAN rebinds and the preview listener share the same counters.
// The dashboard and the separate admin listener are outside this boundary.
type trafficCounters struct{ rx, tx atomic.Uint64 }
type meteredListener struct {
	net.Listener
	totals *trafficCounters
}
type meteredConn struct {
	net.Conn
	totals *trafficCounters
}

func (l meteredListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return &meteredConn{c, l.totals}, nil
}
func (c *meteredConn) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	c.totals.rx.Add(uint64(n))
	return n, err
}
func (c *meteredConn) Write(p []byte) (int, error) {
	n, err := c.Conn.Write(p)
	c.totals.tx.Add(uint64(n))
	return n, err
}
func (s *HostServer) Traffic() (received, sent uint64) {
	return s.traffic.rx.Load(), s.traffic.tx.Load()
}
