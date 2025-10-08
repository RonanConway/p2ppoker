package p2p

import (
	"bytes"
	"fmt"
	"io"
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

func (p *Peer) Send(b []byte) error {
	_, err := p.conn.Write(b)
	return err
}

// Holds the configuratuion settings for this server
type ServerConfig struct {
	Version    string
	ListenAddr string
}

type Message struct {
	Payload io.Reader
	From    net.Addr
}

// Main struct representing the network server itself
type Server struct {
	ServerConfig

	handler Handler

	listener net.Listener
	// RW mutex needed for when multiple goroutines try to read/write from
	// peers map
	mu sync.RWMutex
	// Map of all currently connected peers
	peers map[net.Addr]*Peer
	// Receive new peer connections from a goroutine
	addPeer chan *Peer
	delPeer chan *Peer
	msgCh   chan *Message
}

// Server constructor
func NewServer(cfg ServerConfig) *Server {

	// Returning a pointer to a Server instance becuase it will get modified with peers and channels
	return &Server{
		ServerConfig: cfg,

		handler: &DefaultHandler{},
		// Initializing empty peers map,
		// key = tcp://192.168.77.190, value = peer tcp connection for it
		peers: make(map[net.Addr]*Peer),
		// Initializing addPeer unbufferd channel
		addPeer: make(chan *Peer),
		delPeer: make(chan *Peer),
		msgCh:   make(chan *Message),
	}
}

// Main startup sequence for the server
func (s *Server) Start() {

	// Starting connectionListener in its own go routine so we don't block here
	go s.connectionListener()

	if err := s.listen(); err != nil {
		panic(err)
	}

	fmt.Printf("Server started on port %s \n", s.ListenAddr)

	// Start to monitor incoming client connections
	s.acceptLoop()
}

// This function runs in a dedicated goroutine constantly waiting for new connections
func (s *Server) acceptLoop() {

	for {
		// s.listener.Accept blocks until a new client connects
		conn, err := s.listener.Accept()
		if err != nil {
			panic(err)
		}

		peer := &Peer{
			conn: conn,
		}

		s.addPeer <- peer

		// TODO ronan, make a real version for this to populate this automatically
		//sending a message to the peer whenever they connect for first time
		peer.Send([]byte(s.Version))

		// Once we have a connection, we launch this new gorotuine to handle
		// data for that connection. This ensures that acceptLoop can instantly go back to waiting for the
		// next client wiuthout being blocked by the data transfer for the current client.
		go s.handleConn(peer)
	}
}

// Handles incoming data from a specific conenction
func (s *Server) handleConn(p *Peer) {

	buf := make([]byte, 1024)
	for {
		// blocks waiting for data from the client
		n, err := p.conn.Read(buf)
		if err != nil {
			break
		}

		s.msgCh <- &Message{
			From:    p.conn.RemoteAddr(),
			Payload: bytes.NewReader(buf[:n]),
		}
	}

	s.delPeer <- p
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

	// Inifinite loop that is always listening for TCP connections.
	for {
		select {

		case peer := <-s.delPeer:
			delete(s.peers, peer.conn.RemoteAddr())
			fmt.Printf("Player disconnected %s: \n", peer.conn.RemoteAddr())

		case peer := <-s.addPeer:
			// Reading peer from the addPeer channel,
			// populate key with network address and value as tcp connection
			s.peers[peer.conn.RemoteAddr()] = peer

			fmt.Printf("New player connected %s: \n", peer.conn.RemoteAddr())
		case msg := <-s.msgCh:
			err := s.handler.HandleMessage(msg)
			if err != nil {
				panic(err)
			}
		}

	}

}
