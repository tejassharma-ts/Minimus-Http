package response

import (
	"fmt"
	"io"
	"strconv"

	"scratch.http/internal/headers"
)

type StatusCode string

type Writer struct {
	write    io.Writer
	initiate bool
	done     bool
}

func NewWriter(writer io.Writer) *Writer {
	return &Writer{
		write: writer,
	}
}

const (
	StatusOk    StatusCode = "HTTP/1.1 200 OK\r\n"
	BadRequest  StatusCode = "HTTP/1.1 400 Bad Request\r\n"
	Forbidden   StatusCode = "HTTP/1.1 403 Forbidden\r\n"
	NotFound    StatusCode = "HTTP/1.1 404 Not Found\r\n"
	ServerError StatusCode = "HTTP/1.1 500 Internal Server Error\r\n"
)

func (w *Writer) WriteStatusLine(statusCode int) error {
	var statusLine StatusCode

	switch statusCode {
	case 200:
		statusLine = StatusOk
	case 400:
		statusLine = BadRequest
	case 403:
		statusLine = Forbidden
	case 404:
		statusLine = NotFound
	case 500:
		statusLine = ServerError
	default:
		return fmt.Errorf("unsupported HTTP status code: %d", statusCode)
	}

	_, err := w.write.Write([]byte(statusLine))
	return err
}

func GetDefaultHeaders(contentLen int) *headers.Headers {
	headers := headers.NewHeaders()
	headers.Set("Content-Length", strconv.Itoa(contentLen))
	headers.Set("Connection", "close")
	headers.Set("Content-Type", "text/plain")

	return headers
}

func (w *Writer) WriteHeaders(headers *headers.Headers) error {
	b := []byte{}
	headers.ForEach(func(key, value string) {
		b = fmt.Appendf(b, "%s:%s\r\n", key, value)
	})
	b = fmt.Append(b, "\r\n")
	_, err := w.write.Write(b)
	return err
}

func (w *Writer) WriteBody(p []byte) (int, error) {
	n, err := w.write.Write(p)

	return n, err
}

func (w *Writer) WriteChunkedBody(p []byte) (int, error) {
	n, err := w.write.Write(p)
	return n, err
}

func (w *Writer) WriteChunkedBodyDone() (int, error) {
	n, err := w.write.Write([]byte("0\r\n\r\n"))
	return n, err
}

func (w *Writer) WriteTrailers(h *headers.Headers) error {
	w.WriteHeaders(h)
	return nil
}
