package server

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
	"time"
)

func isValidInput(s string) bool {
	for _, r := range s {
		if r < 32 || r > 126 {
			return false
		}
	}
	return true
}

func registerUser(conn net.Conn) string {
	reader := bufio.NewReader(conn)
	for {
		conn.Write([]byte("[ENTER YOUR NAME]: "))

		proposedName, err := reader.ReadString('\n')
		if err != nil {
			log.Printf("Failed to read name: %v", err)
			return ""
		}

		proposedName = strings.TrimSpace(proposedName)

		if len(proposedName) > 15 {
			conn.Write([]byte("Name is too long, 15 characters is the limit\n"))
			continue
		}

		if !isValidInput(proposedName) {
			conn.Write([]byte("Name contains invalid characters. Please use only printable ASCII.\n"))
			continue
		}

		mutex.Lock()
		if _, exists := connections[proposedName]; exists || proposedName == "" {
			mutex.Unlock()
			conn.Write([]byte("Name already in use or invalid, please try again.\n"))
			continue
		}
		connections[proposedName] = conn
		mutex.Unlock()

		return proposedName
	}
}

func chatLoop(conn net.Conn, senderID string) {
	defer func() {
		sendAll(senderID+" disconnected\n", senderID, false)
		log.Printf("Client disconnected: %s", senderID)
	}()

	mutex.Lock()
	for _, msg := range storage {
		conn.Write([]byte(msg))
	}
	mutex.Unlock()

	log.Printf("Client connected: %s", senderID)
	sendAll(senderID+" connected\n", senderID, false)

	reader := bufio.NewReader(conn)
	for {
		messageContent, err := reader.ReadString('\n')
		if err != nil {
			log.Printf("Read error from %s: %v", senderID, err)
			return
		}

		messageContent = strings.TrimSpace(messageContent)

		if !isValidInput(messageContent) {
			conn.Write([]byte("Message contains invalid characters. Please use only printable ASCII.\n"))
			logMessage(senderID,conn)
			continue
		}

		if messageContent == "" {
			continue
		}

		t := time.Now()
		const layout = "2006-01-02 15:04:05"
		formattedTime := t.Format(layout)

		message := fmt.Sprintf("[%s][%s]: %s", formattedTime, senderID, messageContent+"\n")

		mutex.Lock()
		if len(storage) >= maxHistorySize {
			storage = append(storage[1:], message)
		} else {
			storage = append(storage, message)
		}
		mutex.Unlock()

		sendAll(message, senderID, false)
	}
}

func logMessage(clientID string, clientConn net.Conn)  {
	t := time.Now()
	const layout = "2006-01-02 15:04:05"
	formattedTime := t.Format(layout)
	message := fmt.Sprintf("[%s][%s]: ", formattedTime, clientID)

	clientConn.Write([]byte(message))
}
