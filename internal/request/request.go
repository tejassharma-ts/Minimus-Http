package request

import (
	"bytes"
	"fmt"
	"io"
	"scratch.http/internal/headers"
	"strconv"
	"strings"
)

var RQ_SEPERATOR = "\r\n"

// Errors
var RQ_MALFORMED = fmt.Errorf("The Request line is malformed.")
var RQ_supported = fmt.Errorf("We only support GET method as of now.")
var RQ_VALIDATION_FAILED = fmt.Errorf("Validation failed.")
var HTTP_VERSION_NOT_SUPPORTED = fmt.Errorf("Http version is not supported.")

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

type Request struct {
	RequestLine RequestLine
	Headers     *headers.Headers
	Body        []byte
	Status      TaskStatus
}

type TaskStatus string

const (
	Initialized TaskStatus = "initialized"
	Done        TaskStatus = "done"
	Headers     TaskStatus = "headers"
	Body        TaskStatus = "body"
)

func validateRQ(chunksRQ []string) (*RequestLine, error) {
	if chunksRQ[0] != "GET" && chunksRQ[0] != "POST" {
		return nil, RQ_supported
	}

	// trust me I write good validations than this
	protocol, version, found := strings.Cut(chunksRQ[2], "/")
	if protocol != "HTTP" || version != "1.1" || !found {
		return nil, HTTP_VERSION_NOT_SUPPORTED
	}

	return &RequestLine{
		Method:        chunksRQ[0],
		RequestTarget: chunksRQ[1],
		HttpVersion:   version,
	}, nil

}

func parseRequestLine(data []byte) (*RequestLine, int, error) {
	pre, _, found := bytes.Cut(data, []byte(RQ_SEPERATOR))
	if !found {
		return nil, 0, nil
	}

	chunksRQ := bytes.Split(pre, []byte(" "))

	// check missing chunk
	if len(chunksRQ) != 3 {
		return nil, 0, RQ_MALFORMED
	}

	// convert [][]byte to []string
	dataStr := make([]string, 0)
	for _, chunk := range chunksRQ {
		dataStr = append(dataStr, string(chunk))
	}

	rqLine, err := validateRQ(dataStr)

	if err != nil {
		return nil, 0, err
	}

	return rqLine, len(pre) + len(RQ_SEPERATOR), nil
}

func (r *Request) parse(data []byte) (int, error) {
	readUpto := 0

	for {
		switch r.Status {
		case Initialized:
			rqLine, n, err := parseRequestLine(data[readUpto:])
			if err != nil {
				r.Status = Done
				return 0, RQ_MALFORMED
			}

			//  we havne't encontered \r\n yet
			// take more bytes
			if n == 0 {
				return readUpto, nil
			}
			// we have successfully parse the request line
			r.RequestLine = *rqLine
			readUpto += n
			r.Status = Headers

		case Headers:
			n, done, err := r.Headers.Parse(data[readUpto:])

			if done {
				r.Status = Body
			}

			//  we havne't encontered \r\n yet
			// take more bytes
			if n == 0 {
				return readUpto, nil
			}

			if err != nil {
				r.Status = Done
				return 0, err
			}

			readUpto += n

		case Body:
			idx := strings.Index(string(data[readUpto:]), RQ_SEPERATOR)
			if idx == 0 {
				// starting \r\n
				readUpto += 2
			}
			contentLength := r.Headers.Get("content-length")
			// no content length header
			if contentLength == "" {
				r.Status = Done // nothing to parse
				return readUpto, nil
			}

			contentLengthI, err := strconv.Atoi(contentLength)

			if contentLengthI == 0 {
				r.Status = Done // nothing to parse
				return readUpto, nil
			}

			if err != nil {
				// ... handle error
				panic(err)
			}

			currentDataLen := len(data[readUpto:])

			// need more bytes
			if currentDataLen < contentLengthI {
				return readUpto, nil
			}
			if currentDataLen > contentLengthI {
				return 0, fmt.Errorf("Body is more than the content-length sent")
			}

			r.Body = append(r.Body, data[readUpto:readUpto+contentLengthI]...)
			r.Status = Done
		case Done:
			return readUpto, nil
		default:
			panic("Something went wrong!")
		}
	}
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	buf := make([]byte, 2042)

	request := Request{
		Status:  Initialized,
		Headers: headers.NewHeaders(),
	}

	readIndex := 0
	for {
		nBytes, readErr := reader.Read(buf[readIndex:])

		// Account for newly received bytes
		readIndex += nBytes

		// Parse everything received so far
		consumed, parseErr := request.parse(buf[:readIndex])

		if parseErr != nil {
			return nil, parseErr
		}

		// Handle EOF only after processing the bytes returned by Read.
		if readErr == io.EOF {
			if request.Status != Done {
				return nil, io.ErrUnexpectedEOF
			}
			break
		}

		if readErr != nil {
			return nil, readErr
		}

		// We'll handle buffer consumption next.
		if consumed > 0 {
			remaining := readIndex - consumed
			copy(buf, buf[consumed:readIndex])
			readIndex = remaining
		}

		// I notice when using curl the this goes to infine loop and get block to Read
		// call eventually waiting for more data
		if request.Status == Done {
			return &request, nil
		}
	}

	return &request, nil
}
