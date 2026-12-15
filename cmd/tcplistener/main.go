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
		fmt.Printf("%+v\n", req.RequestLine)
	}
}
