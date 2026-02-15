package server

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"

	"github.com/tomkmangattu/myredis/src/resp"
)

// quit is a channel used to signal the server to shut down gracefully.
// wg is a WaitGroup that tracks active goroutines to ensure clean shutdown.
type Server struct {
	listenAddr string
	listener   net.Listener
	quit       chan struct{}
	wg         sync.WaitGroup
}

func New(addr string) *Server {
	return &Server{
		listenAddr: addr,
		quit:       make(chan struct{}),
	}
}

func (s *Server) Start() error {
	ln, err := net.Listen("tcp", s.listenAddr)
	if err != nil {
		return fmt.Errorf("failed to bind to %s: %w", s.listenAddr, err)
	}
	s.listener = ln
	log.Printf("myredis server listening on %s", s.listenAddr)

	// Go routine that wait for os shutdown signals
	go s.handleShutdownSignals()

	s.acceptLoop()

	s.wg.Wait()
	log.Println("server shutdown cleanly")
	return nil
}

func (s *Server) Stop() {
	close(s.quit)
	s.listener.Close()
}

func (s *Server) acceptLoop() {
	for {
		conn, err := s.listener.Accept() // Calls Accept() on the server's listener to wait for new connections
		if err != nil {
			select {
			case <-s.quit: // If Accept() returns an error, checks if the server is shutting down by reading from the quit channel; if so, returns immediately to stop the loop
				return
			default:
				log.Printf("accept error : %v", err)
				continue
			}
		}
		s.wg.Add(1) // Increments the WaitGroup counter by 1
		go func() {
			defer s.wg.Done() // Schedules wg.Done() (decrements the counter by 1)
			s.handleConnection(conn)
		}() // The () at the end immediately invokes it
	}
}

func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()
	addr := conn.RemoteAddr().String()
	log.Printf("client connected: %s", addr)

	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	parser := resp.NewParser(reader)
	respWriter := resp.NewWriter(writer)

	for {
		value, err := parser.Read()
		if err != nil {
			if err != io.EOF {
				log.Printf("read error from %s: %v", addr, err)
			}
			break
		}

		if value.Type != resp.Array || len(value.Array) == 0 {
			respWriter.Write(resp.ErrorVal("ERR invalid command format"))
			respWriter.Flush()
			continue
		}

		cmd := strings.ToUpper(value.Array[0].Str)
		args := value.Array[1:]

		var response resp.Value
		switch cmd {
		case "PING":
			if len(args) > 0 {
				response = resp.BulkStringVal(args[0].Str)
			} else {
				response = resp.StringVal("PONG")
			}
		case "ECHO":
			if len(args) != 1 {
				response = resp.ErrorVal("ERR wrong number of arguments for 'echo' command")
			} else {
				response = resp.BulkStringVal(args[0].Str)
			}
		case "COMMAND":
			// Stub — redis-cli sends COMMAND DOCS on connect.
			response = resp.ArrayVal([]resp.Value{})
		default:
			response = resp.ErrorVal(fmt.Sprintf("ERR unknown command '%s'", cmd))
		}

		if err := respWriter.Write(response); err != nil {
			log.Printf("write error to %s: %v", addr, err)
			break
		}
		if err := respWriter.Flush(); err != nil {
			log.Printf("flush error to %s: %v", addr, err)
			break
		}
	}

	log.Printf("client disconnected: %s", addr)
}

func (s *Server) handleShutdownSignals() {
	sigCh := make(chan os.Signal, 1)                      // Creates a buffered channel to receive OS signals with a capacity of 1.
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM) // Registers the channel to receive SIGINT (Ctrl+C) and SIGTERM (termination request) signals.

	select {
	case sig := <-sigCh:
		log.Printf("received signal %s, shutting down...", sig)
		s.Stop()
	case <-s.quit:
		// Server is already shutting down
	}
}
