package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"

	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// The key a request context keeps its user under.
type userKey struct{}

// A file's bytes, which a route answers with as they are and not as JSON.
type Content struct {
	Type  string // the media type, such as image/png
	Bytes []byte
}

// A file of a page shown in a sandboxed frame, which a route answers with as it is.
type FramedContent struct {
	Type  string // the media type, such as text/html
	Bytes []byte
}

// Returns an http server for the routes attaching the authenticated user to every request.
func Server[U any](routes http.Handler, userOf func(net.Conn) U) *http.Server {
	return &http.Server{
		Handler: routes,
		ConnContext: func(ctx context.Context, connection net.Conn) context.Context {
			return context.WithValue(ctx, userKey{}, userOf(connection))
		},
	}
}

// Runs the method as the request's user with the request's JSON body, and answers with what it returns as JSON, or with its error. A query's fields are read as the body's are. A method that takes or returns nothing uses struct{} there, and one that returns Content or FramedContent answers with its bytes.
func JSON[U, In, Out any](method func(U, In) (Out, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(userKey{}).(U)
		answer(w, r, func(input In) (Out, error) { return method(user, input) })
	}
}

// Does as JSON for a route whose path names what the method acts on, such as /api/profiles/{name}: the method also takes what the path holds for the parameter.
func JSONFor[U, In, Out any](parameter string, method func(U, string, In) (Out, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(userKey{}).(U)
		answer(w, r, func(input In) (Out, error) { return method(user, r.PathValue(parameter), input) })
	}
}

// Runs the method with what the request sends and answers with what it returns: nothing, content as it is, or JSON.
func answer[In, Out any](w http.ResponseWriter, r *http.Request, method func(In) (Out, error)) {
	// read what the request sends
	input, err := inputOf[In](r)
	if err != nil {
		refuse(w, http.StatusBadRequest, err)
		return
	}

	// run the method
	output, err := method(input)
	if err != nil {
		refuse(w, statusOf(err), err)
		return
	}

	// answer
	switch output := any(output).(type) {
	case struct{}:
		w.WriteHeader(http.StatusNoContent)
	case Content:
		sendContent(w, output)
	case FramedContent:
		sendFramedContent(w, output)
	default:
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(output)
	}
}

// Returns what a request sends a route: the fields of its query, each as text, then its JSON body when there is one.
func inputOf[In any](r *http.Request) (In, error) {
	var input In

	// read the query
	if query := r.URL.Query(); len(query) > 0 {
		fields := map[string]string{}
		for name := range query {
			fields[name] = query.Get(name)
		}
		content, err := json.Marshal(fields)
		if err == nil {
			err = json.Unmarshal(content, &input)
		}
		if err != nil {
			return input, fmt.Errorf("the request's query is not what this route takes: %w", err)
		}
	}

	// read the JSON body
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil && !errors.Is(err, io.EOF) {
		return input, fmt.Errorf("the request body is not the JSON this route takes: %w", err)
	}

	return input, nil
}

// Answers with a file's bytes. The sandbox keeps a script in one, such as an SVG's, from running when a browser opens it by itself.
func sendContent(w http.ResponseWriter, content Content) {
	w.Header().Set("Content-Type", content.Type)
	w.Header().Set("Content-Security-Policy", "sandbox")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(content.Bytes)
}

// Answers with a file of a page in a sandboxed frame, where its scripts run with no origin. The frame's origin is null, so it loads a script only if null is allowed.
func sendFramedContent(w http.ResponseWriter, content FramedContent) {
	w.Header().Set("Content-Type", content.Type)
	w.Header().Set("Content-Security-Policy", "sandbox allow-scripts")
	w.Header().Set("Access-Control-Allow-Origin", "null")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(content.Bytes)
}

// Returns the status an error is answered with.
func statusOf(err error) int {
	switch failure.KindOf(err) {
	case failure.KindNotFound:
		return http.StatusNotFound
	case failure.KindTaken:
		return http.StatusConflict
	case failure.KindInternal:
		return http.StatusInternalServerError
	}

	return http.StatusBadRequest
}

// Answers that the request failed, with the status and the error.
func refuse(w http.ResponseWriter, status int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

// Serves http on the listener.
func Serve(ctx context.Context, listener net.Listener, server *http.Server) error {
	// shut down when ctx is cancelled
	go func() {
		<-ctx.Done()
		_ = server.Shutdown(context.Background())
	}()

	// serve until then
	if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}
