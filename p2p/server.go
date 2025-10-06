package p2p

import (
	"fmt"
	"net"
	"sync"
)

// Server will listen on an address, manages connections to multiple peers
// and uses RWMutx and channels for thread safe operations.

// Represents a remote client or node that has connected to the server
type Peer struct {
	// This field holds the active TCP network connection between
	// the server and this peer
	conn net.Conn
}

// Holds the configuratuion settings for this server
type ServerConfig struct {
	ListenAddr string
}

// Main struct representing the network server itself
type Server struct {
	ServerConfig

	listener net.Listener
	// RW mutex needed for when multiple goroutines try to read/write from
	// peers map
	mu sync.RWMutex
	// Map of all currently connected peers
	peers map[net.Addr]*Peer
	// Receive new peer connections from a goroutine
	addPeer chan *Peer
}

// Server constructor
func NewServer(cfg ServerConfig) *Server {

	return &Server{
		ServerConfig: cfg,
		// Initializing empty peers map
		peers: make(map[net.Addr]*Peer),
		// Initializing addPeer unbufferd channel
		addPeer: make(chan *Peer),
	}
}

// Main startup sequence for the server
func (s *Server) Start() {
	go s.connectionListener()

	if err := s.listen(); err != nil {
		panic(err)
	}

	fmt.Printf("Server started on port %s", s.ListenAddr)

	// Start to monitor incoming client connections
	s.acceptLoop()
}

// Handles incoming data from a specific conenction
func (s *Server) handleConn(conn net.Conn) {
	buf := make([]byte, 1024)
	for {
		// blocks waiting for data from the client
		n, err := conn.Read(buf)
		if err != nil {
			break
		}

		// print the received data to console
		fmt.Println(string(buf[:n]))
	}

}

// This function runs in a dedicated goroutine constantly waiting for new connections
func (s *Server) acceptLoop() {

	for {
		// s.listener.Accept blocks until a new client connects
		conn, err := s.listener.Accept()
		if err != nil {
			panic(err)
		}

		// Once we have a connection, we launch this new gorotuine to handle
		// data for that connection. This ensures that acceptLoop can instantly go back to waiting for the
		// next client wiuthout being blocked by the data transfer for the current client.
		go s.handleConn(conn)
	}

}

func (s *Server) listen() error {
	ln, err := net.Listen("tcp", s.ListenAddr)
	if err != nil {
		return err
	}

	s.listener = ln
	return nil
}

func (s *Server) connectionListener() {

	for {
		select {
		case peer := <-s.addPeer:
			s.peers[peer.conn.RemoteAddr()] = peer
			fmt.Printf("New player connected %s", peer.conn.RemoteAddr())
		}
	}

}
