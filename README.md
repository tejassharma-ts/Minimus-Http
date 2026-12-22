# Minimus-Http

A minimal HTTP/1.1 server written from scratch in Go, directly on top of TCP sockets. It doesn't use `net/http` for serving. Parsing requests, writing responses and chunked encoding are all done by hand.

This is a learning project and a work in progress.

## What it does

- Parses the request line, headers and body (`Content-Length`) as bytes arrive on the connection
- Writes status lines, headers and bodies
- Streams responses with `Transfer-Encoding: chunked` and sends trailers after the body
- Handles each connection in its own goroutine

Only `GET` and `POST` over `HTTP/1.1` are supported.

## Layout

```
cmd/httpserver     demo server built on the library
cmd/tcplistener    raw TCP listener that prints each parsed request
internal/request   request-line, header and body parsing
internal/headers   header storage and parsing
internal/response  response writer: status line, headers, body, chunks, trailers
internal/server    listener and per-connection handler loop
```

## Running

```sh
go run ./cmd/httpserver
```

The server listens on port `6969`. Demo routes:

| Route              | Response                                                    |
| ------------------ | ----------------------------------------------------------- |
| `/not-found`       | 404                                                         |
| `/bad-request`     | 400                                                         |
| `/forbidden`       | 403                                                         |
| `/server-meltdown` | 500                                                         |
| `/httpbin/<path>`  | Proxies `GET` to httpbingo.org as a chunked response, with `X-Content-SHA256` and `X-Content-Length` trailers |
| anything else      | 200                                                         |

```sh
curl -i localhost:6969/not-found
curl --raw -i localhost:6969/httpbin/stream/5
```

To see what the parser makes of a raw request, run the TCP listener instead:

```sh
go run ./cmd/tcplistener
```

## Tests

```sh
go test ./...
```
