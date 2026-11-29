// Package jsonrpc is a JSON-RPC 2.0 connection with messages framed by a Content-Length header,
// as the Language Server Protocol frames them; Coddy and its plugins both use it.
package jsonrpc

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"
	"sync"

	"github.com/akrck02/go-renderer/failure"
)

// Handler answers the other side's requests, each on its own goroutine, and notifications, whose
// result is dropped. UnknownMethod and BadMessage are replied with JSON-RPC's codes for them.
type Handler func(method string, params json.RawMessage) (result any, err error)

// Conn is a JSON-RPC 2.0 connection to another program.
type Conn struct {
	writer    io.Writer
	writeLock sync.Mutex

	lock    sync.Mutex
	nextID  int64
	pending map[int64]chan message
	closed  bool
	err     error // why the connection ended

	handler Handler
	done    chan struct{}
}

// message is a request (method and id), a notification (method only) or a reply (id only).
type message struct {
	JSONRPC string           `json:"jsonrpc"`
	ID      *json.RawMessage `json:"id,omitempty"`
	Method  string           `json:"method,omitempty"`
	Params  json.RawMessage  `json:"params,omitempty"`
	Result  json.RawMessage  `json:"result,omitempty"`
	Error   *replyError      `json:"error,omitempty"`
}

type replyError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// NewConn starts a connection that reads the other side's output and writes its input.
func NewConn(reader io.Reader, writer io.Writer, handler Handler) *Conn {
	conn := &Conn{writer: writer, pending: map[int64]chan message{}, handler: handler, done: make(chan struct{})}
	go conn.read(bufio.NewReader(reader))
	return conn
}

// Done is closed once the connection has ended; Err then says why.
func (conn *Conn) Done() <-chan struct{} { return conn.done }

// Err is why the connection ended: nil while it runs.
func (conn *Conn) Err() error {
	conn.lock.Lock()
	defer conn.lock.Unlock()
	return conn.err
}

// Call sends a request and decodes its reply into result (nil drops it); it stops early when
// requestContext is done or the connection ends.
func (conn *Conn) Call(requestContext context.Context, method string, params, result any) error {
	reply := make(chan message, 1)
	conn.lock.Lock()
	if conn.closed {
		conn.lock.Unlock()
		return failure.Wrap(Stopped, method, conn.err)
	}
	conn.nextID++
	id := conn.nextID
	conn.pending[id] = reply
	conn.lock.Unlock()
	defer conn.forget(id)
	raw := json.RawMessage(strconv.FormatInt(id, 10))
	if err := conn.send(message{ID: &raw, Method: method}, params); err != nil {
		return err
	}
	select {
	case <-requestContext.Done():
		_ = conn.Notify("$/cancelRequest", map[string]int64{"id": id}) // given up either way
		return requestContext.Err()
	case <-conn.done:
		return failure.Wrap(Stopped, method, conn.Err())
	case answer := <-reply:
		return decodeReply(method, answer, result)
	}
}

func decodeReply(method string, answer message, result any) error {
	if answer.Error != nil {
		return failure.Wrap(RequestFailed, method+": "+answer.Error.Message, nil)
	}
	if result == nil || len(answer.Result) == 0 || string(answer.Result) == "null" {
		return nil
	}
	if err := json.Unmarshal(answer.Result, result); err != nil {
		return failure.Wrap(BadMessage, method, err)
	}
	return nil
}

func (conn *Conn) forget(id int64) {
	conn.lock.Lock()
	delete(conn.pending, id)
	conn.lock.Unlock()
}

// Notify sends a message that wants no reply.
func (conn *Conn) Notify(method string, params any) error {
	return conn.send(message{Method: method}, params)
}

func (conn *Conn) send(outgoing message, params any) error {
	outgoing.JSONRPC = "2.0"
	if params != nil {
		encoded, err := json.Marshal(params)
		if err != nil {
			return failure.Wrap(BadMessage, outgoing.Method, err)
		}
		outgoing.Params = encoded
	}
	return conn.write(outgoing)
}

func (conn *Conn) write(outgoing message) error {
	body, err := json.Marshal(outgoing)
	if err != nil {
		return failure.Wrap(BadMessage, outgoing.Method, err)
	}
	conn.writeLock.Lock()
	defer conn.writeLock.Unlock()
	if _, err := io.WriteString(conn.writer, "Content-Length: "+strconv.Itoa(len(body))+"\r\n\r\n"); err != nil {
		return failure.Wrap(Stopped, outgoing.Method, err)
	}
	if _, err := conn.writer.Write(body); err != nil {
		return failure.Wrap(Stopped, outgoing.Method, err)
	}
	return nil
}

func (conn *Conn) read(reader *bufio.Reader) {
	for {
		incoming, err := readMessage(reader)
		if err != nil {
			conn.end(err)
			return
		}
		conn.dispatch(incoming)
	}
}

// dispatch hands a reply to its waiting request, and other messages to the handler.
func (conn *Conn) dispatch(incoming message) {
	if incoming.Method == "" {
		if incoming.ID == nil {
			return
		}
		id, err := strconv.ParseInt(string(*incoming.ID), 10, 64)
		conn.lock.Lock()
		reply, waiting := conn.pending[id]
		conn.lock.Unlock()
		if err == nil && waiting {
			reply <- incoming
		}
		return
	}
	if incoming.ID == nil {
		conn.answer(incoming) // in order: a didChange is never handled before its didOpen
		return
	}
	go conn.answer(incoming) // a request may take long, and must not hold up the others
}

func (conn *Conn) answer(incoming message) {
	var result any
	var err error
	if conn.handler != nil {
		result, err = conn.handler(incoming.Method, incoming.Params)
	}
	if incoming.ID == nil {
		return
	}
	reply := message{JSONRPC: "2.0", ID: incoming.ID}
	if err != nil {
		reply.Error = &replyError{Code: replyCode(err), Message: err.Error()}
	} else if encoded, err := json.Marshal(result); err != nil {
		reply.Error = &replyError{Code: failedCode, Message: err.Error()}
	} else {
		reply.Result = encoded
	}
	_ = conn.write(reply) // fails only on a closed connection, which the reader reports
}

// JSON-RPC's codes for the error of a reply.
const (
	methodNotFoundCode = -32601
	invalidParamsCode  = -32602
	// failedCode is the first code JSON-RPC leaves to servers: understood, but could not be done
	failedCode = -32000
)

func replyCode(err error) int {
	switch {
	case errors.Is(err, UnknownMethod):
		return methodNotFoundCode
	case errors.Is(err, BadMessage):
		return invalidParamsCode
	}
	return failedCode
}

func (conn *Conn) end(reason error) {
	conn.lock.Lock()
	defer conn.lock.Unlock()
	if conn.closed {
		return
	}
	conn.closed, conn.err = true, reason
	close(conn.done)
}

func readMessage(reader *bufio.Reader) (message, error) {
	length := -1
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return message{}, failure.Wrap(Stopped, "reading a header", err)
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break
		}
		name, value, found := strings.Cut(line, ":")
		if found && strings.EqualFold(strings.TrimSpace(name), "Content-Length") {
			length, err = strconv.Atoi(strings.TrimSpace(value))
			if err != nil {
				return message{}, failure.Wrap(BadMessage, line, err)
			}
		}
	}
	return readBody(reader, length)
}

// badMessageShown is how many bytes of an unreadable message its error shows.
const badMessageShown = 80

// largestMessage keeps a broken header from taking all the memory; language servers send a few
// megabytes at most.
const largestMessage = 64 << 20

func readBody(reader *bufio.Reader, length int) (message, error) {
	if length < 0 {
		return message{}, failure.Wrap(BadMessage, "no Content-Length", nil)
	}
	if length > largestMessage {
		return message{}, failure.Wrap(MessageTooLarge, strconv.Itoa(length)+" bytes", nil)
	}
	body := make([]byte, length)
	if _, err := io.ReadFull(reader, body); err != nil {
		return message{}, failure.Wrap(Stopped, "reading a message", err)
	}
	var incoming message
	if err := json.Unmarshal(body, &incoming); err != nil {
		return message{}, failure.Wrap(BadMessage, string(body[:min(len(body), badMessageShown)]), err)
	}
	return incoming, nil
}
