package grpc

import (
	"context"
	"fmt"
	"net"
)

type Server struct {
	listener net.Listener
	port     string
}

func NewServer(port string) *Server {
	return &Server{
		port: port,
	}
}

func (s *Server) Start() error {
	var err error
	s.listener, err = net.Listen("tcp", ":"+s.port)
	if err != nil {
		return fmt.Errorf("failed to listen: %v", err)
	}

	fmt.Printf("gRPC server listening on port %s\n", s.port)
	return nil
}

func (s *Server) Stop() error {
	if s.listener != nil {
		return s.listener.Close()
	}
	return nil
}

type QueryRequest struct {
	Query string
	Db    string
}

type QueryResponse struct {
	Result string
	Error  string
}

type CollectionRequest struct {
	Name string
	Db   string
}

type CollectionResponse struct {
	Documents string
	Error     string
}

var _ = context.Background()
