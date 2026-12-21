package httpserver

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// How long a stream stays quiet before it says it is still there, so nothing between brood and the page takes the connection for dead.
const keepAliveEvery = 15 * time.Second

// Streams what the method's channel gives to the request's user as server-sent events, each as JSON, until the channel closes or the page goes away. The method also returns what stops its channel.
func EventStream[U, Event any](method func(U) (<-chan Event, func())) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// start listening
		events, stop := method(r.Context().Value(userKey{}).(U))
		defer stop()

		// open the stream, so the page knows it is heard before the first event
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		if err := http.NewResponseController(w).Flush(); err != nil {
			return
		}

		sendEvents(w, r, events)
	}
}

// Writes each event as it comes, and a comment whenever the stream has been quiet, until the events end, the page goes away or a write fails.
func sendEvents[Event any](w http.ResponseWriter, r *http.Request, events <-chan Event) {
	quiet := time.NewTicker(keepAliveEvery)
	defer quiet.Stop()

	for {
		// wait for something to say
		frame := ": still here\n\n"
		select {
		case event, open := <-events:
			if !open {
				return
			}
			said, err := json.Marshal(event)
			if err != nil {
				return
			}
			frame = fmt.Sprintf("data: %s\n\n", said)
			quiet.Reset(keepAliveEvery)
		case <-quiet.C:
		case <-r.Context().Done():
			return
		}

		// say it
		if _, err := fmt.Fprint(w, frame); err != nil {
			return
		}
		if err := http.NewResponseController(w).Flush(); err != nil {
			return
		}
	}
}
