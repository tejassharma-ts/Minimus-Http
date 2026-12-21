package server

import (
	"bytes"
	"fmt"
	"io"
	"net"

	"scratch.http/internal/request"
	"scratch.http/internal/response"
)

type HandlerError struct {
	StatusCode int
	Message    string
}

type Handler func(w io.Writer, req *request.Request) *HandlerError

type Server struct {
	listener net.Listener
	handler  Handler
}

func (s *Server) Close() error {
	return s.listener.Close()
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()

	headers := response.GetDefaultHeaders(0)
	r, err := request.RequestFromReader(conn)
	if err != nil {
		response.WriteStatusLine(conn, 400)
		response.WriteHeaders(conn, headers)
	}

	writer := bytes.NewBuffer([]byte{})
	handleError := s.handler(writer, r)

	var body []byte = nil
	statusCode := 200
	if handleError != nil {
		statusCode = handleError.StatusCode
		body = []byte(handleError.Message)
	} else {
		body = writer.Bytes()
	}

	headers.Replace("Content-length", fmt.Sprintf("%d", len(body)))
	response.WriteStatusLine(conn, statusCode)
	response.WriteHeaders(conn, headers)
	conn.Write(body)

}

func (s *Server) listen() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return
		}
		go s.handle(conn)
	}
}

func Serve(port int, handler Handler) (*Server, error) {
	l, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}

	s := &Server{
		listener: l,
		handler:  handler,
	}

	go s.listen()

	return s, nil
}
