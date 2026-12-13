package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
)

var chunkSize = 8

func getLinesChannel(f io.ReadCloser) <-chan string {
	out := make(chan string)

	buf := make([]byte, chunkSize)
	currentLine := ""
	go func() {
		defer close(out)
		for {
			nRead, err := f.Read(buf)

			if err != nil && err != io.EOF {
				log.Fatal(err)
			}

			if err == io.EOF {
				break
			}

			data := buf[:nRead]

			if newLineIndex := bytes.IndexByte(data, '\n'); newLineIndex != -1 {
				currentLine += string(buf[:newLineIndex])

				out <- currentLine
				currentLine = ""
				currentLine = string(buf[newLineIndex+1:])
			} else {
				currentLine += string(data)
			}
		}

		// if last line won't have new line (\n)
		if currentLine != "" {
			out <- currentLine
		}
	}()

	return out
}

func main() {
	listner, err := net.Listen("tcp", ":6969")
	if err != nil {
		// log.Fatal("Running listening failed...")
		log.Fatal(err)
	}

	for {
		fmt.Println("Accepting...")
		conn, err := listner.Accept()

		if err != nil {
			log.Fatal("Can't accept the connection...")
		}
		for line := range getLinesChannel(conn) {
			fmt.Println(line)
		}
	}
}
