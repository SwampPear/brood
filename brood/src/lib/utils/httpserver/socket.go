package httpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"unicode/utf8"

	"github.com/coder/websocket"
)

// RFC 6455 caps a close frame's reason at 123 bytes.
const closeReasonBytes = 123

// The most a page may send in one message: a large paste.
const socketReadLimit = 16 * 1024 * 1024

// A page's end of a WebSocket, which carries JSON messages both ways.
type Socket struct {
	connection *websocket.Conn
	ctx        context.Context // ends with the request
}

// Upgrades the request to a WebSocket and runs the method as the request's user with the fields of its query, until the method returns. The method closes the socket with why; one it leaves open is dropped.
func SocketFor[U, In any](method func(U, In, *Socket)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// read what the request asks for
		input, err := inputOf[In](r)
		if err != nil {
			refuse(w, http.StatusBadRequest, err)
			return
		}

		// upgrade, with the library's own check of the origin off: OnlyKnownPages has refused a page that is not listed
		connection, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
		if err != nil {
			return
		}
		defer func() { _ = connection.CloseNow() }()
		connection.SetReadLimit(socketReadLimit)

		method(r.Context().Value(userKey{}).(U), input, &Socket{connection: connection, ctx: r.Context()})
	}
}

// Sends the page a message as JSON.
func (s *Socket) Send(message any) error {
	content, err := json.Marshal(message)
	if err != nil {
		return err
	}

	return s.connection.Write(s.ctx, websocket.MessageText, content)
}

// Waits for the page's next text message and returns it. It fails once the socket has closed.
func (s *Socket) Read() (string, error) {
	for {
		kind, content, err := s.connection.Read(s.ctx)
		if err != nil {
			return "", err
		}
		if kind == websocket.MessageText {
			return string(content), nil
		}
	}
}

// Closes the socket with a code and a reason, which is cut to what a close frame holds, and waits a moment for the page to answer.
func (s *Socket) Close(code int, reason string) {
	for len(reason) > closeReasonBytes {
		_, last := utf8.DecodeLastRuneInString(reason)
		reason = reason[:len(reason)-last]
	}
	_ = s.connection.Close(websocket.StatusCode(code), reason)
}
