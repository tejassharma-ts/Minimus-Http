package headers

import (
	"bytes"
	"fmt"
)

type Headers map[string]string

var RQ_SEPERATOR = "\r\n"

func parseHeader(data []byte) (string, string, int, error) {
	// check for that seperator
	pre, _, found := bytes.Cut(data, []byte(RQ_SEPERATOR))

	if !found {
		return "", "", 0, nil
	}
	parts := bytes.SplitN(pre, []byte(":"), 2)

	if len(parts) != 2 {
		return "", "", 0, fmt.Errorf("Malformed header")
	}

	name := parts[0]
	value := bytes.Trim(parts[1], " ")

	if len(name) == 0 || bytes.HasPrefix(name, []byte(" ")) || bytes.Contains(name, []byte(" ")) {
		return "", "", 0, fmt.Errorf("Malformed field name")

	}

	return string(name), string(value), len(pre) + len(RQ_SEPERATOR), nil
}

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	read := 0

	for {
		idx := bytes.Index(data[read:], []byte(RQ_SEPERATOR))

		// done no more headers now
		if idx == 0 {
			break
		}

		// loop because we want to parse multiple headers at once if it is in the data buffer
		key, value, n, err := parseHeader(data[read:])
		if err != nil {
			return 0, false, err
		}
		// not enough bytes
		if len(key) == 0 || len(value) == 0 {
			return read, false, nil
		}
		h[key] = value
		read += n
	}

	return read, true, nil
}

func NewHeaders() Headers {
	return make(Headers)
}

// GET \config HTTP/1.1\r\n Host: localhost:42069\r\n User-agenet: firefox\r\n\r\n
