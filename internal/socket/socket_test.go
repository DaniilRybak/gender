package socket

import (
	"net"
	"testing"
	"time"

	"jetson-chick-sexing/domain"

	"github.com/stretchr/testify/require"
)

func TestConnect_Success(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer ln.Close()

	addr := ln.Addr().String()

	// accept in background
	go func() {
		c, _ := ln.Accept()
		if c != nil {
			c.Close()
		}
	}()

	conn, err := Connect(addr, time.Second)
	require.NoError(t, err)
	_ = conn.Close()
}

func TestConnect_Refused(t *testing.T) {
	// find a free port by listening and closing
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	ln.Close()

	_, err = Connect(addr, time.Second)
	require.Error(t, err)
}

func TestConnect_Timeout(t *testing.T) {
	// use a non-routable IP to cause timeout quickly
	addr := "10.255.255.1:81"
	_, err := Connect(addr, 100*time.Millisecond)
	require.Error(t, err)
}

func TestConnectConfig_Helper(t *testing.T) {
	cfg := &domain.Config{SocketHost: "127.0.0.1", SocketPort: 1}
	_, err := ConnectConfig(cfg, 10*time.Millisecond)
	require.Error(t, err)
}

func TestConnect_EmptyAddress(t *testing.T) {
	_, err := Connect("", time.Second)
	require.Error(t, err)
}

func TestConnect_NoTimeoutUsesDial(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer ln.Close()

	addr := ln.Addr().String()
	go func() {
		c, _ := ln.Accept()
		if c != nil {
			c.Close()
		}
	}()

	conn, err := Connect(addr, 0)
	require.NoError(t, err)
	_ = conn.Close()
}

func TestConnectWithRetry_SuccessAndFail(t *testing.T) {
	// success case
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer ln.Close()
	addr := ln.Addr().String()
	go func() {
		c, _ := ln.Accept()
		if c != nil {
			c.Close()
		}
	}()
	conn, err := ConnectWithRetry(addr, 50*time.Millisecond, 3, 10*time.Millisecond)
	require.NoError(t, err)
	_ = conn.Close()

	// fail case: closed port
	ln2, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr2 := ln2.Addr().String()
	ln2.Close()
	_, err = ConnectWithRetry(addr2, 50*time.Millisecond, 3, 10*time.Millisecond)
	require.Error(t, err)
}
