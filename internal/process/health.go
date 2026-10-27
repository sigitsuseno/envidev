package process

import (
	"fmt"
	"net"
	"net/http"
	"time"
)

// TCPHealth dials the given address (host:port) within timeout.
func TCPHealth(address string, timeout time.Duration) error {
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return err
	}
	return conn.Close()
}

// HTTPHealth GETs url and returns an error if status >= 400 or request fails.
func HTTPHealth(url string, timeout time.Duration) error {
	client := &http.Client{Timeout: timeout}
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("http status %d", resp.StatusCode)
	}
	return nil
}
