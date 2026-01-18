package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

func main() {
	conn, err := net.Dial("tcp", "192.168.135.34:8080")
	if err != nil {
		fmt.Println("Error connecting to server:", err)
		return
	}
	defer conn.Close()

	reader := bufio.NewReader(conn)
	input := bufio.NewReader(os.Stdin)

	// Goroutine per te lexuar mesazhet nga serveri
	go func() {
		for {
			serverMsg, err := reader.ReadString('\n')
			if err != nil {
				fmt.Println("\nDisconnected from server")
				os.Exit(0)
			}
			serverMsg = strings.TrimSpace(serverMsg)
			fmt.Println(serverMsg)
		}
	}()

	// Loop kryesor per te derguar input nga perdoruesi
	for {
		fmt.Print("> ")
		text, err := input.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading input:", err)
			break
		}
		text = strings.TrimSpace(text)

		// Dergo input-in ne server
		_, err = conn.Write([]byte(text + "\n"))
		if err != nil {
			fmt.Println("Error sending to server:", err)
			break
		}
	}
}
