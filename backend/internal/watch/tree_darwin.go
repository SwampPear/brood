//go:build darwin && cgo

package watch

import (
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsevents"
)

// dropped is the stream saying it lost events, so anything may have changed.
const dropped = fsevents.MustScanSubDirs | fsevents.UserDropped | fsevents.KernelDropped

// watchTree is one FSEvents stream over the whole folder. The kernel keeps the journal, so nothing is held open per folder or file, as kqueue would, and there is nothing to skip: what is heard in an ignored folder is dropped by heard. FSEvents names paths with every link resolved, /tmp as /private/tmp, so they are turned back to the folder as given.
func watchTree(dir string, heard func(path string), _ func(folder string) bool) (func(), error) {
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil, err
	}
	stream := &fsevents.EventStream{
		Paths:   []string{real},
		Latency: 50 * time.Millisecond,
		Flags:   fsevents.FileEvents | fsevents.NoDefer,
		Events:  make(chan []fsevents.Event, 64),
	}
	if err := stream.Start(); err != nil {
		return nil, err
	}
	stopped := make(chan struct{})
	go func() {
		for {
			select {
			case batch := <-stream.Events:
				for _, event := range batch {
					if event.Flags&dropped != 0 {
						heard(dir)
						continue
					}
					inside, found := strings.CutPrefix("/"+strings.TrimPrefix(event.Path, "/"), real)
					if found {
						heard(dir + inside)
					}
				}
			case <-stopped:
				return
			}
		}
	}()
	// Stopping waits on a callback already on its way in, which waits on the listener still reading.
	return func() {
		go func() {
			stream.Stop()
			close(stopped)
		}()
	}, nil
}
