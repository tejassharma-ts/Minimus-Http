package headers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequestLineParse(t *testing.T) {
	// Test: Multiple valid headers
	headers := NewHeaders()
	data := []byte("Host: localhost:42069\r\nUser-Agent: firefox\r\nAccept: */*\r\n\r\n")

	n, done, err := headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, "localhost:42069", headers.Get("Host"))
	assert.Equal(t, "firefox", headers.Get("User-Agent"))
	assert.Equal(t, "*/*", headers.Get("Accept"))
	assert.Equal(t, len(data)-2, n)
	assert.True(t, done)

	// Test: Header with multiple colons
	headers = NewHeaders()
	data = []byte("Referer: https://example.com:8080/path\r\n\r\n")

	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, "https://example.com:8080/path", headers.Get("Referer"))
	assert.True(t, done)

	// Test: Leading whitespace in value
	headers = NewHeaders()
	data = []byte("Host:    localhost:42069\r\n\r\n")

	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, "localhost:42069", headers.Get("Host"))
	assert.True(t, done)

	// Test: Trailing whitespace in value
	headers = NewHeaders()
	data = []byte("Host: localhost:42069   \r\n\r\n")

	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, "localhost:42069", headers.Get("Host"))
	assert.True(t, done)

	// Test: Invalid spacing before field name
	headers = NewHeaders()
	data = []byte("       Host: localhost:42069\r\n\r\n")

	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: Missing colon
	headers = NewHeaders()
	data = []byte("Host localhost:42069\r\n\r\n")

	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: Empty field name
	headers = NewHeaders()
	data = []byte(": localhost:42069\r\n\r\n")

	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	headers = NewHeaders()
	data = []byte("Host: localhost:42069\r\nAccept: */*\r\n\r\n")

	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, "*/*", headers.Get("Accept"))
	assert.True(t, done)

	// TODO: add a support for this. Since the header is valid but should rejected by server
	// not the parser
	// Test: Empty header value
	// headers = NewHeaders()
	// data = []byte("Host:\r\n\r\n")
	//
	// n, done, err = headers.Parse(data)
	// require.NoError(t, err)
	// assert.Equal(t, "", headers["Host"])
	// assert.Equal(t, len(data)-2, n)
	// assert.True(t, done)

	// Test: Header value containing commas
	headers = NewHeaders()
	data = []byte("Accept: text/html, application/json, */*\r\n\r\n")

	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, "text/html, application/json, */*", headers.Get("Accept"))
	assert.True(t, done)

	// Test: Incomplete header
	headers = NewHeaders()
	data = []byte("Host: local")

	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: Multiple headers, last one incomplete
	headers = NewHeaders()
	data = []byte("Host: localhost:42069\r\nUser-Agent: fire")

	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, "localhost:42069", headers.Get("Host"))
	assert.NotContains(t, headers.headers, "User-Agent")
	assert.Equal(t, 23, n)
	assert.False(t, done)

	// Test: Empty input
	headers = NewHeaders()
	data = []byte("")

	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: Only terminating CRLF
	headers = NewHeaders()
	data = []byte("\r\n")

	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, 0, n)
	assert.True(t, done)

	// TODO: Host: localhost\n\n
	// Test: Invalid line ending (LF instead of CRLF)
	// headers = NewHeaders()
	// data = []byte("Host: localhost\n\n")
	//
	// n, done, err = headers.Parse(data)
	// require.Error(t, err)
	// assert.Equal(t, 0, n)
	// assert.False(t, done)

	// Test: case sensitivity
	headers = NewHeaders()
	data = []byte("H©st: localhost:42069\r\n\r\n")

	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.NotContains(t, headers.headers, "Host")
	assert.False(t, done)

	headers = NewHeaders()
	data = []byte("Accept: text/html\r\nAccept: application/json\r\nAccept: application/xml\r\n\r\n")
	n, done, err = headers.Parse(data)
	assert.Equal(t, "text/html, application/json, application/xml", headers.Get("Accept"))


	headers = NewHeaders()
	data = []byte("GET / HTTP/1.1\r\nHost localhost:42069\r\n\r\n")

	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.False(t, done)
}
