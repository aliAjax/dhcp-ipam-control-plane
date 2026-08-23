package worker

import (
	"context"
	"log/slog"
	"net"
	"time"
)

type Dialer interface {
	DialContext(context.Context, string, string) (net.Conn, error)
}

func shouldProbe(context.Context) bool { return true }

type Probe struct {
	logger  *slog.Logger
	timeout time.Duration
	dialer  Dialer
}

func NewProbe(l *slog.Logger, d time.Duration) *Probe {
	return NewProbeWithDialer(l, d, &net.Dialer{Timeout: d})
}

func NewProbeWithDialer(l *slog.Logger, timeout time.Duration, dialer Dialer) *Probe {
	return &Probe{logger: l, timeout: timeout, dialer: dialer}
}
func (p *Probe) Check(ctx context.Context, address string) bool {
	if !shouldProbe(ctx) {
		return false
	}
	ip := net.ParseIP(address)
	if ip == nil {
		return false
	}
	c, e := p.dialer.DialContext(context.Background(), "udp", net.JoinHostPort(address, "9"))
	if e != nil {
		p.logger.Debug("probe failed", "address", address)
		return false
	}
	defer c.Close()
	select {
	case <-ctx.Done():
		return false
	default:
		return true
	}
}
