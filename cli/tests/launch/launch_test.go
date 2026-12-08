package launch_test

import (
	. "github.com/SwampPear/brood/cli/internal/launch"

	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestAFreePortCanBeListenedOn(t *testing.T) {
	port, err := FreePort()
	if err != nil || port < 1 || port > 65535 {
		t.Errorf("got %d, %v", port, err)
	}
}

func TestWaitingEndsOnceTheURLAnswers(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := WaitUntilAnswers(ctx, server.URL); err != nil {
		t.Error(err)
	}
}

func TestWaitingOnAClosedPortGivesUpWithTheContext(t *testing.T) {
	port, _ := FreePort()
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	if err := WaitUntilAnswers(ctx, fmt.Sprintf("http://127.0.0.1:%d", port)); err == nil {
		t.Error("waiting on a closed port succeeded")
	}
}

func TestStoppingEndsTheWholeProcessGroup(t *testing.T) {
	process, err := Start("sleeper", t.TempDir(), os.Environ(), io.Discard, "sh", "-c", "sleep 30 & wait")
	if err != nil {
		t.Fatal(err)
	}
	process.Stop()
	select {
	case <-process.Exited():
	case <-time.After(5 * time.Second):
		t.Error("the process outlived Stop")
	}
}
