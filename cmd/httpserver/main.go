package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"scratch.http/internal/headers"
	"scratch.http/internal/request"
	"scratch.http/internal/response"
	"scratch.http/internal/server"
)

const port = 6969

func main() {
	server, err := server.Serve(port, func(w *response.Writer, req *request.Request) {
		uri := req.RequestLine.RequestTarget
		h := response.GetDefaultHeaders(0)

		body := []byte("Technically passed")
		status := 200

		proxy := strings.Index(uri, "httpbin")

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

		if proxy != -1 {
			if req.RequestLine.Method == "GET" {

				// TODO: handle found?
				_, rest, _ := strings.Cut(uri, "/httpbin")

				validUrl := "https://httpbingo.org" + rest
				resp, err := http.Get(validUrl)
				if err != nil {
					status = 500
					body = []byte("Internal Server Error")
				}

				defer resp.Body.Close()

				w.WriteStatusLine(status)
				h.Set("Transfer-Encoding", "chunked")
				h.Set("Trailer", "X-Content-SHA256")
				h.Set("Trailer", "X-Content-Length")
				h.Remove("Content-Length")

				w.WriteHeaders(h)
				buf := make([]byte, 20)
				fullBody := []byte{}
				for {
					readBytes, err := resp.Body.Read(buf)
					readChunk := buf[:readBytes]

					// to shitty in performace
					if readBytes > 0 {
						hexSize := fmt.Sprintf("%x\r\n", readBytes)
						body := string(readChunk) + "\r\n"
						chunk := []byte(hexSize + body)

						// keeping track of chunks
						fullBody = append(fullBody, readChunk...)
						w.WriteBody(chunk)
					}
					if err == io.EOF {
						break
					}
					if err != nil {
						break
					}
				}
				hash := sha256.Sum256(fullBody)
				hashString := hex.EncodeToString(hash[:])
				trailers := headers.NewHeaders()
				trailers.Set("X-Content-SHA256", hashString)
				trailers.Set("X-Content-Length", fmt.Sprintf("%d", len(fullBody)))

				// Terminating chunk
				w.WriteBody([]byte("0\r\n"))

				w.WriteHeaders(trailers)
			}

		} else {
			w.WriteStatusLine(status)

			h.Replace("Content-length", fmt.Sprintf("%d", len(body)))
			w.WriteHeaders(h)
			w.WriteBody(body)
		}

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
