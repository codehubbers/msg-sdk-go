package transport

import (
	"bytes"
	"encoding/binary"
	"net"
	"testing"
	"time"
)

func TestTCPTransportFramingRoundTrip(t *testing.T) {
	ln, err := Listen("127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen failed: %v", err)
	}
	defer ln.Close()

	errCh := make(chan error, 1)
	go func() {
		srv, err := Accept(ln)
		if err != nil {
			errCh <- err
			return
		}
		defer srv.Close()

		for i := 0; i < 3; i++ {
			msg, err := srv.Receive()
			if err != nil {
				errCh <- err
				return
			}
			if err := srv.Send(msg); err != nil {
				errCh <- err
				return
			}
		}
		errCh <- nil
	}()

	client := &TCPTransport{}
	if err := client.DialTimeout(ln.Addr().String(), 2*time.Second); err != nil {
		t.Fatalf("DialTimeout failed: %v", err)
	}
	defer client.Close()

	// Test empty, small, and >4096-byte payloads back-to-back without coalescing bugs.
	messages := [][]byte{
		{},
		[]byte("hello mesh"),
		bytes.Repeat([]byte("A"), 12*1024),
	}

	for _, msg := range messages {
		if err := client.Send(msg); err != nil {
			t.Fatalf("Send failed: %v", err)
		}
	}

	for i, want := range messages {
		got, err := client.Receive()
		if err != nil {
			t.Fatalf("Receive #%d failed: %v", i, err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("message #%d mismatch: got %d bytes, want %d bytes", i, len(got), len(want))
		}
	}

	if err := <-errCh; err != nil {
		t.Fatalf("server error: %v", err)
	}
}

func TestTCPTransportRejectsOversizedFrame(t *testing.T) {
	c1, c2 := net.Pipe()
	defer c1.Close()
	defer c2.Close()

	sender := &TCPTransport{conn: c1}
	if err := sender.Send(make([]byte, MaxFrameSize+1)); err == nil {
		t.Fatal("expected Send to reject oversized payload")
	}

	receiver := &TCPTransport{conn: c2}
	go func() {
		var hdr [4]byte
		binary.BigEndian.PutUint32(hdr[:], MaxFrameSize+1)
		_, _ = c1.Write(hdr[:])
	}()

	if _, err := receiver.Receive(); err == nil {
		t.Fatal("expected Receive to reject oversized frame header")
	}
}

func TestTCPTransportUnconnectedErrors(t *testing.T) {
	tr := &TCPTransport{}
	if err := tr.Send([]byte("x")); err == nil {
		t.Fatal("expected Send error when unconnected")
	}
	if _, err := tr.Receive(); err == nil {
		t.Fatal("expected Receive error when unconnected")
	}
	if err := tr.Close(); err == nil {
		t.Fatal("expected Close error when unconnected")
	}
}
