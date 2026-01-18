package main

import (
	"bufio"
	"net"
	"strings"
	"testing"
	"time"
)

// Mock server për testim
func startMockServer(t *testing.T, port string, handler func(net.Conn)) net.Listener {
	listener, err := net.Listen("tcp", "127.0.0.1:"+port)
	if err != nil {
		t.Fatalf("Failed to start mock server: %v", err)
	}

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go handler(conn)
		}
	}()

	return listener
}

// Test 1: Testimi i lidhjes me serverin
func TestConnectionToServer(t *testing.T) {
	// Nis mock server
	listener := startMockServer(t, "9001", func(conn net.Conn) {
		defer conn.Close()
	})
	defer listener.Close()

	time.Sleep(100 * time.Millisecond)

	// Provoj lidhjen
	conn, err := net.Dial("tcp", "127.0.0.1:9001")
	if err != nil {
		t.Fatalf("Expected successful connection, got error: %v", err)
	}
	defer conn.Close()

	t.Log("Connection test passed")
}

// Test 2: Testimi i dërgimit të mesazheve
func TestSendingMessages(t *testing.T) {
	receivedMessages := make(chan string, 1)

	listener := startMockServer(t, "9002", func(conn net.Conn) {
		defer conn.Close()
		reader := bufio.NewReader(conn)
		msg, _ := reader.ReadString('\n')
		receivedMessages <- strings.TrimSpace(msg)
	})
	defer listener.Close()

	time.Sleep(100 * time.Millisecond)

	conn, err := net.Dial("tcp", "127.0.0.1:9002")
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	testMessage := "Hello Server"
	_, err = conn.Write([]byte(testMessage + "\n"))
	if err != nil {
		t.Fatalf("Failed to send message: %v", err)
	}

	select {
	case msg := <-receivedMessages:
		if msg != testMessage {
			t.Errorf("Expected '%s', got '%s'", testMessage, msg)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Timeout waiting for message")
	}

	t.Log("Send message test passed")
}

// Test 3: Testimi i marrjes së mesazheve nga serveri
func TestReceivingMessages(t *testing.T) {
	serverMessage := "Welcome to server"

	listener := startMockServer(t, "9003", func(conn net.Conn) {
		defer conn.Close()
		conn.Write([]byte(serverMessage + "\n"))
	})
	defer listener.Close()

	time.Sleep(100 * time.Millisecond)

	conn, err := net.Dial("tcp", "127.0.0.1:9003")
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	reader := bufio.NewReader(conn)
	msg, err := reader.ReadString('\n')
	if err != nil {
		t.Fatalf("Failed to read message: %v", err)
	}

	msg = strings.TrimSpace(msg)
	if msg != serverMessage {
		t.Errorf("Expected '%s', got '%s'", serverMessage, msg)
	}

	t.Log("Receive message test passed")
}

// Test 4: Testimi i mesazheve të shumta
func TestMultipleMessages(t *testing.T) {
	messages := []string{"msg1", "msg2", "msg3"}
	receivedCount := 0

	listener := startMockServer(t, "9004", func(conn net.Conn) {
		defer conn.Close()
		reader := bufio.NewReader(conn)
		for {
			_, err := reader.ReadString('\n')
			if err != nil {
				break
			}
			receivedCount++
		}
	})
	defer listener.Close()

	time.Sleep(100 * time.Millisecond)

	conn, err := net.Dial("tcp", "127.0.0.1:9004")
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}

	for _, msg := range messages {
		_, err = conn.Write([]byte(msg + "\n"))
		if err != nil {
			t.Fatalf("Failed to send message: %v", err)
		}
	}

	conn.Close()
	time.Sleep(200 * time.Millisecond)

	if receivedCount != len(messages) {
		t.Errorf("Expected %d messages, received %d", len(messages), receivedCount)
	}

	t.Log("Multiple messages test passed")
}

// Test 5: Testimi i mbylljes së lidhjes nga serveri
func TestServerDisconnection(t *testing.T) {
	listener := startMockServer(t, "9005", func(conn net.Conn) {
		conn.Close() // Mbyll lidhjen menjëherë
	})
	defer listener.Close()

	time.Sleep(100 * time.Millisecond)

	conn, err := net.Dial("tcp", "127.0.0.1:9005")
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}

	reader := bufio.NewReader(conn)
	_, err = reader.ReadString('\n')

	if err == nil {
		t.Error("Expected error when server closes connection")
	}

	t.Log("Server disconnection test passed")
}

// Test 6: Testimi i mesazheve të zbrazëta
func TestEmptyMessages(t *testing.T) {
	listener := startMockServer(t, "9006", func(conn net.Conn) {
		defer conn.Close()
		reader := bufio.NewReader(conn)
		msg, _ := reader.ReadString('\n')
		if strings.TrimSpace(msg) != "" {
			t.Error("Expected empty message")
		}
	})
	defer listener.Close()

	time.Sleep(100 * time.Millisecond)

	conn, err := net.Dial("tcp", "127.0.0.1:9006")
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	_, err = conn.Write([]byte("\n"))
	if err != nil {
		t.Fatalf("Failed to send empty message: %v", err)
	}

	time.Sleep(100 * time.Millisecond)
	t.Log("Empty message test passed")
}

// Test 7: Testimi i lidhjes me server që nuk ekziston
func TestConnectionToNonExistentServer(t *testing.T) {
	conn, err := net.Dial("tcp", "127.0.0.1:9999")
	if err == nil {
		conn.Close()
		t.Error("Expected error when connecting to non-existent server")
	}

	t.Log("Non-existent server test passed")
}
