package fs

import (
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsevents"
)

// dropped is the stream saying it lost events, so anything may have changed.
const dropped = fsevents.MustScanSubDirs | fsevents.UserDropped | fsevents.KernelDropped

// WatchTree calls heard with every path changed under dir, and with dir itself when the stream lost events, until the function it returns is called. It is one FSEvents stream over the whole folder, so brood builds for macOS alone. The kernel keeps the journal, so nothing is held open per folder or file, as kqueue would, and there is nothing to skip: heard drops what it does not want. FSEvents names paths with every link resolved, /tmp as /private/tmp, so they are turned back to the folder as given.
func WatchTree(dir string, heard func(path string)) (func(), error) {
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
