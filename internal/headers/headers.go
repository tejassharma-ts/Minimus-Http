package headers

import (
	"bytes"
	"fmt"
	"strings"
)

type Headers struct {
	headers map[string]string
}

var RQ_SEPERATOR = "\r\n"

func token(headerName string) bool {

	for _, char := range headerName {
		found := false
		if char >= 'A' && char <= 'Z' || char >= 'a' && char <= 'z' || char <= '0' && char <= '9' {
			found = true
		}

		switch char {
		case '!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~':
			found = true
		}

		if !found {
			return false
		}
	}
	return true
}

func (h *Headers) Get(name string) string {
	return h.headers[strings.ToLower(name)]
}

func (h *Headers) Set(key, value string) {
	lowerValue := strings.ToLower(key)
	if existingValues, ok := h.headers[lowerValue]; ok {
		h.headers[strings.ToLower(key)] = fmt.Sprintf("%s, %s", existingValues, value)
	} else {
		h.headers[strings.ToLower(key)] = value
	}
}

func (h *Headers) Replace(key, value string) {
	h.headers[strings.ToLower(key)] = value
}

func (h *Headers) Remove(key string) {
	delete(h.headers, key)
}

func (h *Headers) Iterate() {
	for key, value := range h.headers {
		fmt.Printf("%s: %s\n", key, value)
	}
}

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

	if !token(string(name)) {
		return "", "", 0, fmt.Errorf("Malformed header name")
	}
	return string(name), string(value), len(pre) + len(RQ_SEPERATOR), nil
}

func (h *Headers) Parse(data []byte) (n int, done bool, err error) {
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
			return read + n, false, nil
		}
		h.Set(key, value)
		read += n
	}

	return read, true, nil
}

func (h *Headers) ForEach(callback func(key, value string)) {
	for key, value := range h.headers {
		callback(key, value)
	}
}

func NewHeaders() *Headers {
	return &Headers{
		headers: map[string]string{},
	}
}

// GET \config HTTP/1.1\r\n Host: localhost:42069\r\n User-agenet: firefox\r\n\r\n
