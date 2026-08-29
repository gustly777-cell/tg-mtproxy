package proxy

import (
	"fmt"
	"log"
	"net"
	"sync/atomic"
	"tg-mtproxy/internal/config"
	"tg-mtproxy/internal/stats"
)

type Server struct {
	cfg      *config.Config
	tracker  *stats.Tracker
	verbose  bool
	listener net.Listener
	closed   atomic.Bool
}

func NewServer(cfg *config.Config, tracker *stats.Tracker, verbose bool) *Server {
	return &Server{cfg: cfg, tracker: tracker, verbose: verbose}
}

func (s *Server) ListenAndServe() error {
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", s.cfg.Port))
	if err != nil {
		return err
	}
	s.listener = ln
	log.Printf("listening on :%d — waiting for connections...", s.cfg.Port)

	for {
		conn, err := ln.Accept()
		if err != nil {
			if s.closed.Load() {
				return nil
			}
			return err
		}
		if s.verbose {
			log.Printf("new connection from %s", conn.RemoteAddr())
		}
		go handleConn(conn, s.cfg.SecretBytes(), s.tracker, s.verbose)
	}
}

func (s *Server) Stop() {
	s.closed.Store(true)
	if s.listener != nil {
		s.listener.Close()
	}
}
