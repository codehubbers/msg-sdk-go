package main

import (
	"fmt"
	"msg-sdk-go/identity"
	"msg-sdk-go/transport"
)

// entry point for the CLI SDK.
func main() {
	fmt.Println("Noise CLI SDK starting up...")

	path := identity.DefaultKeypairPath()
	kp, created, err := identity.LoadOrCreateKeypair(path)
	if err != nil {
		fmt.Println("Failed to load or create keypair:", err)
		return
	}
	if created {
		fmt.Println("Generated new keypair at:", path)
	} else {
		fmt.Println("Loaded existing keypair from:", path)
	}
	fmt.Printf("Public Key: %x\n", kp.PublicKey)

	testTCPTransport()
}

// testTCPTransport establishes a TCP connection and sends/receives a framed message.
func testTCPTransport() {
	tcp := &transport.TCPTransport{}

	if err := tcp.Dial("localhost:8080"); err != nil {
		fmt.Println("Error connecting:", err)
		return
	}
	defer tcp.Close()

	fmt.Println("Connected to localhost:8080")

	msg := []byte("Hello from SDK test!")
	if err := tcp.Send(msg); err != nil {
		fmt.Println("Error sending message:", err)
		return
	}

	reply, err := tcp.Receive()
	if err != nil {
		fmt.Println("Error receiving message:", err)
		return
	}

	fmt.Println("Received:", string(reply))
}
