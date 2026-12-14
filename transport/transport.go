package transport

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"time"
)

const (
	// DefaultDialTimeout is used when dialing a TCP peer.
	DefaultDialTimeout = 10 * time.Second
	// MaxFrameSize bounds a single length-prefixed frame (1 MiB) to prevent
	// unbounded allocations from malformed or adversarial headers.
	MaxFrameSize = 1 << 20
)

// Transport defines the behavior of a connection medium.
type Transport interface {
	Dial(address string) error
	Send(data []byte) error
	Receive() ([]byte, error)
	Close() error
}

// TCPTransport implements Transport over TCP using 4-byte big-endian
// length-prefixed frames.
type TCPTransport struct {
	mu   sync.Mutex
	conn net.Conn
}

// Dial connects to a remote TCP peer at address with DefaultDialTimeout.
func (t *TCPTransport) Dial(address string) error {
	return t.DialTimeout(address, DefaultDialTimeout)
}

// DialTimeout connects to a remote TCP peer at address using timeout.
func (t *TCPTransport) DialTimeout(address string, timeout time.Duration) error {
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return fmt.Errorf("TCP dial failed: %w", err)
	}
	t.mu.Lock()
	t.conn = conn
	t.mu.Unlock()
	return nil
}

// Listen starts a TCP listener on address.
func Listen(address string) (net.Listener, error) {
	ln, err := net.Listen("tcp", address)
	if err != nil {
		return nil, fmt.Errorf("TCP listen failed: %w", err)
	}
	return ln, nil
}

// Accept waits for the next connection on ln and wraps it in a TCPTransport.
func Accept(ln net.Listener) (*TCPTransport, error) {
	if ln == nil {
		return nil, errors.New("listener is nil")
	}
	conn, err := ln.Accept()
	if err != nil {
		return nil, fmt.Errorf("TCP accept failed: %w", err)
	}
	return &TCPTransport{conn: conn}, nil
}

// Send writes a length-prefixed frame to the TCP connection.
func (t *TCPTransport) Send(data []byte) error {
	if len(data) > MaxFrameSize {
		return fmt.Errorf("frame size %d exceeds maximum %d", len(data), MaxFrameSize)
	}

	t.mu.Lock()
	conn := t.conn
	t.mu.Unlock()
	if conn == nil {
		return errors.New("no active TCP connection")
	}

	var header [4]byte
	binary.BigEndian.PutUint32(header[:], uint32(len(data)))
	buffers := net.Buffers{header[:], data}
	if _, err := buffers.WriteTo(conn); err != nil {
		return err
	}
	return nil
}

// Receive reads a single length-prefixed frame from the TCP connection.
func (t *TCPTransport) Receive() ([]byte, error) {
	t.mu.Lock()
	conn := t.conn
	t.mu.Unlock()
	if conn == nil {
		return nil, errors.New("no active TCP connection")
	}

	var header [4]byte
	if _, err := io.ReadFull(conn, header[:]); err != nil {
		return nil, err
	}

	length := binary.BigEndian.Uint32(header[:])
	if length > MaxFrameSize {
		return nil, fmt.Errorf("incoming frame size %d exceeds maximum %d", length, MaxFrameSize)
	}

	payload := make([]byte, length)
	if _, err := io.ReadFull(conn, payload); err != nil {
		return nil, err
	}
	return payload, nil
}

// Close closes the TCP connection.
func (t *TCPTransport) Close() error {
	t.mu.Lock()
	conn := t.conn
	t.conn = nil
	t.mu.Unlock()
	if conn == nil {
		return errors.New("no active TCP connection to close")
	}
	return conn.Close()
}
