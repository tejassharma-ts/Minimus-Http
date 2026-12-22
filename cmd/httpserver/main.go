package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"scratch.http/internal/request"
	"scratch.http/internal/response"
	"scratch.http/internal/server"
)

const port = 6969

func main() {
	server, err := server.Serve(port, func(w *response.Writer, req *request.Request) {
		uri := req.RequestLine.RequestTarget
		headers := response.GetDefaultHeaders(0)

		body := []byte("Technically passed")
		status := 200

		switch uri {
		case "/not-found":
			status = 404
			body = []byte("Not Found")

		case "/server-meltdown":
			status = 500
			body = []byte("Internal Server Error")

		case "/bad-request":
			status = 400
			body = []byte("Bad Request")

		case "/forbidden":
			status = 403
			body = []byte("Forbidden")
		}

		w.WriteStatusLine(status)

		headers.Replace("Content-length", fmt.Sprintf("%d", len(body)))
		w.WriteHeaders(headers)
		w.WriteBody(body)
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
