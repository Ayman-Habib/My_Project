package server

import (
	"log"
	"net"
	"os"
	"sync"
)

const maxHistorySize = 100
const maxConnections = 10

var connected int
var connections = make(map[string]net.Conn)
var mutex = &sync.Mutex{}
var storage []string

func StartServer(address string) {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatalf("failed to start, err: %v", err)
	}
	defer listener.Close()

	log.Printf("Listening on %s", address)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("failed to accept connection: %v", err)
			continue
		}

		mutex.Lock()
		if connected >= maxConnections {
			mutex.Unlock()
			conn.Write([]byte("Server is at max capacity. Please try again later.\n"))
			conn.Close()
			continue
		}
		connected++
		mutex.Unlock()

		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	var senderID string

	defer func() {
		mutex.Lock()
		connected--
		if senderID != "" {
			delete(connections, senderID)
		}
		mutex.Unlock()
		conn.Close()
	}()

	data, err := os.ReadFile("linuxLogo.txt")
	if err != nil {
		log.Printf("Error reading file: %v", err)
		data = []byte("linux logo missing \n")
	}

	conn.Write([]byte(data))

	senderID = registerUser(conn)
	if senderID == "" {
		return
	}

	chatLoop(conn, senderID)
}

func sendAll(message string, senderID string, includeSender bool) {
	mutex.Lock()
	defer mutex.Unlock()

	for clientID, clientConn := range connections {
		if includeSender || clientID != senderID {
			clientConn.Write([]byte("\n" + message))
		}
		logMessage(clientID, clientConn)
	}
}
