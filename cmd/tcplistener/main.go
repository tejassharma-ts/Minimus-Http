package main

import (
	"fmt"
	"log"
	"net"

	"scratch.http/internal/request"
)

func main() {
	listner, err := net.Listen("tcp", ":6969")
	if err != nil {
		log.Fatal("Running listening failed...")
	}

	for {
		fmt.Println("Accepting...")
		conn, err := listner.Accept()

		if err != nil {
			log.Fatal("Can't accept the connection...")
		}
		req, err := request.RequestFromReader(conn)
		if err != nil {
			log.Println(err)
			conn.Close()
			continue
		}
		fmt.Printf("Request line:\n")
		fmt.Printf("Method: %s\n", req.RequestLine.Method)
		fmt.Printf("Target: %s\n", req.RequestLine.RequestTarget)
		fmt.Printf("Version: %s\n", req.RequestLine.HttpVersion)

		fmt.Printf("Headers: \n")
		req.Headers.Iterate()
		fmt.Printf("Body: \n")
		fmt.Println(string(req.Body))
	}
}
