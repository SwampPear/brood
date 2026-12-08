package api

import (
	"encoding/json"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/SwampPear/brood/backend/internal/app"
)

// treeLooked is how often a watched tree is read again. The sidebar shows names and nothing else, so reading what it reads is enough to notice any change it would show, and costs no descriptor per file the way a kqueue watch does on a Mac.
const treeLooked = time.Second

// treeWatch reads the open project's tree once for every page watching it, and only while one is.
type treeWatch struct {
	workspace *app.Workspace

	mutex    sync.Mutex
	watchers map[chan struct{}]bool
	looking  bool
}

func newTreeWatch(workspace *app.Workspace) *treeWatch {
	return &treeWatch{workspace: workspace, watchers: map[chan struct{}]bool{}}
}

func (watch *treeWatch) shape() string {
	trees, err := watch.workspace.Tree()
	if err != nil {
		return "error: " + err.Error()
	}
	shape, _ := json.Marshal(trees)
	return string(shape)
}

func (watch *treeWatch) join() chan struct{} {
	watch.mutex.Lock()
	defer watch.mutex.Unlock()
	changed := make(chan struct{}, 1)
	watch.watchers[changed] = true
	if !watch.looking {
		watch.looking = true
		go watch.look(watch.shape())
	}
	return changed
}

func (watch *treeWatch) leave(changed chan struct{}) {
	watch.mutex.Lock()
	defer watch.mutex.Unlock()
	delete(watch.watchers, changed)
}

func (watch *treeWatch) look(last string) {
	ticker := time.NewTicker(treeLooked)
	defer ticker.Stop()
	for range ticker.C {
		watch.mutex.Lock()
		if len(watch.watchers) == 0 {
			watch.looking = false
			watch.mutex.Unlock()
			return
		}
		watch.mutex.Unlock()
		shape := watch.shape()
		if shape == last {
			continue
		}
		last = shape
		watch.mutex.Lock()
		for changed := range watch.watchers {
			select {
			case changed <- struct{}{}:
			default:
			}
		}
		watch.mutex.Unlock()
	}
}

// serve tells a page each time the open project's tree changes on disk, whoever changed it, so the sidebar can read it again.
func (watch *treeWatch) serve(webOrigins []string) http.HandlerFunc {
	changedFrame, _ := json.Marshal(map[string]string{"type": "changed"})
	return func(writer http.ResponseWriter, request *http.Request) {
		if !slices.Contains(webOrigins, request.Header.Get("Origin")) {
			write(writer, http.StatusForbidden, map[string]string{"error": "This origin cannot watch the tree."})
			return
		}
		socket, err := websocket.Accept(writer, request, &websocket.AcceptOptions{InsecureSkipVerify: true})
		if err != nil {
			return
		}
		defer socket.CloseNow()
		gone := socket.CloseRead(request.Context())
		changed := watch.join()
		defer watch.leave(changed)
		for {
			select {
			case <-gone.Done():
				return
			case <-changed:
				if socket.Write(gone, websocket.MessageText, changedFrame) != nil {
					return
				}
			}
		}
	}
}
