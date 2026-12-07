//go:build linux

package main

import (
	"context"
	"runtime"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// startPeerWatch runs watchPeerDisconnect on a locked OS thread and returns that
// thread's id, the client end of the socket and the watched context.
func startPeerWatch(t *testing.T) (tid, client int, ctx context.Context, exited <-chan struct{}) {
	t.Helper()
	pair, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_SEQPACKET|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	stop, done, tids := make(chan struct{}), make(chan struct{}), make(chan int, 1)
	go func() {
		defer close(done)
		runtime.LockOSThread() // never unlocked: the thread ends with the goroutine
		tids <- unix.Gettid()
		watchPeerDisconnect(ctx, pair[0], cancel, stop)
	}()
	t.Cleanup(func() {
		close(stop)
		<-done
		cancel()
		_ = unix.Close(pair[0])
		_ = unix.Close(pair[1])
	})
	return <-tids, pair[1], ctx, done
}

// A signal interrupts poll with EINTR (SA_RESTART never applies to poll). That is
// not a disconnect: cancelling here killed healthy checkouts with exit 125.
func TestPeerWatchSurvivesInterruptedPoll(t *testing.T) {
	tid, _, ctx, exited := startPeerWatch(t)
	for i := 0; i < 100; i++ {
		select {
		case <-exited:
			t.Fatalf("watcher gave up after %d signals with the peer still connected (ctx: %v)", i, ctx.Err())
		default:
		}
		if err := unix.Tgkill(unix.Getpid(), tid, unix.SIGURG); err != nil {
			t.Fatalf("signal watcher thread: %v", err)
		}
		time.Sleep(2 * time.Millisecond)
	}
	if ctx.Err() != nil {
		t.Fatalf("interrupted poll cancelled a connected peer: %v", ctx.Err())
	}
}

func TestPeerWatchCancelsOnDisconnect(t *testing.T) {
	_, client, ctx, _ := startPeerWatch(t)
	if err := unix.Shutdown(client, unix.SHUT_RDWR); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ctx.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("a real disconnect did not cancel the operation")
	}
}
