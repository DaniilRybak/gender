package socket

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"os"
	"time"

	"jetson-chick-sexing/domain"
)

func Connect(addr string, timeout time.Duration) (net.Conn, error) {
	if addr == "" {
		return nil, fmt.Errorf("empty address")
	}
	if timeout <= 0 {
		return net.Dial("tcp", addr)
	}
	return net.DialTimeout("tcp", addr, timeout)
}

func ConnectConfig(cfg *domain.Config, timeout time.Duration) (net.Conn, error) {
	if cfg == nil {
		return nil, fmt.Errorf("nil config")
	}
	if cfg.UseTLS {
		return connectTLS(cfg, timeout)
	}
	return Connect(cfg.Address(), timeout)
}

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

// connectTLS устанавливает TLS-соединение с проверкой корневого сертификата.
func connectTLS(cfg *domain.Config, timeout time.Duration) (net.Conn, error) {
	rootCAs := x509.NewCertPool()
	if cfg.TLSCAPath != "" {
		caBytes, err := os.ReadFile(cfg.TLSCAPath)
		if err != nil {
			return nil, fmt.Errorf("read ca: %w", err)
		}
		if ok := rootCAs.AppendCertsFromPEM(caBytes); !ok {
			return nil, fmt.Errorf("failed to append CA certs")
		}
	}

	addr := cfg.Address()
	tlsCfg := &tls.Config{
		RootCAs:            rootCAs,
		ServerName:         cfg.SocketHost,
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: false,
	}

	dialer := &net.Dialer{Timeout: timeout}
	conn, err := tls.DialWithDialer(dialer, "tcp", addr, tlsCfg)
	if err != nil {
		return nil, fmt.Errorf("tls dial: %w", err)
	}
	return conn, nil
}
