package request

import (
	"bytes"
	"fmt"
	"io"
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
	status      TaskStatus
}

type TaskStatus string

const (
	Initialized TaskStatus = "initialized"
	Done        TaskStatus = "done"
)

func validateRQ(chunksRQ []string) (*RequestLine, error) {
	if chunksRQ[0] != "GET" {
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
		rqLine, n, err := parseRequestLine(data[readUpto:])
		if err != nil {
			r.status = Done
			return 0, RQ_MALFORMED
		}

		//  we havne't encontered \r\n yet
		// take more bytes
		if n == 0 {
			break
		}
		// we have successfully parse the request line
		r.RequestLine = *rqLine
		r.status = Done
		return readUpto, nil
	}
	return readUpto, nil
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	buf := make([]byte, 2042)

	request := Request{
		status: Initialized,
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
			if request.status != Done {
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
	}

	return &request, nil
}
