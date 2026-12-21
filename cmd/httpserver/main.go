package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"syscall"

	"scratch.http/internal/request"
	"scratch.http/internal/server"
)

const port = 6969

func main() {
	server, err := server.Serve(port, func(w io.Writer, req *request.Request) *server.HandlerError {
		uri := req.RequestLine.RequestTarget
		fmt.Println(uri)
		switch uri {
		case "/not-found":
			return &server.HandlerError{
				StatusCode: 404,
				Message:    "looks like this page went on vacation",
			}
		case "/server-meltdown":
			return &server.HandlerError{
				StatusCode: 500,
				Message:    "well, that wasn't supposed to happen",
			}
		case "/bad-request":
			return &server.HandlerError{
				StatusCode: 400,
				Message:    "what exactly were you trying to do?\n",
			}
		case "/forbidden":
			return &server.HandlerError{
				StatusCode: 403,
				Message:    "nice try, but you're not invited",
			}
		default:
			w.Write([]byte("all systems operational. carry on!"))
		}

		return nil
	})
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}
