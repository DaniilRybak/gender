package socket

import (
	"fmt"
	"net"
	"time"

	"jetson-chick-sexing/domain"
)

// Connect connects to the given TCP address with an optional timeout.
// If timeout <= 0, a blocking Dial is used.
func Connect(addr string, timeout time.Duration) (net.Conn, error) {
	if addr == "" {
		return nil, fmt.Errorf("empty address")
	}
	if timeout <= 0 {
		return net.Dial("tcp", addr)
	}
	return net.DialTimeout("tcp", addr, timeout)
}

// ConnectConfig connects using a domain.Config Address().
func ConnectConfig(cfg *domain.Config, timeout time.Duration) (net.Conn, error) {
	if cfg == nil {
		return nil, fmt.Errorf("nil config")
	}
	return Connect(cfg.Address(), timeout)
}

// ConnectWithRetry attempts to connect multiple times with an interval between tries.
// If retries <= 0 it performs a single attempt.
func ConnectWithRetry(addr string, timeout time.Duration, retries int, interval time.Duration) (net.Conn, error) {
	if addr == "" {
		return nil, fmt.Errorf("empty address")
	}
	attempts := 1
	if retries > 0 {
		attempts = retries
	}
	var lastErr error
	for i := 0; i < attempts; i++ {
		conn, err := Connect(addr, timeout)
		if err == nil {
			return conn, nil
		}
		lastErr = err
		if i < attempts-1 {
			time.Sleep(interval)
		}
	}
	return nil, lastErr
}
