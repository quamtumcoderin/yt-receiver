package playback

import (
	"errors"
	"testing"
)

type fakeOpener struct {
	opened   []string
	failures map[string]error
}

func (f *fakeOpener) Open(target string) error {
	f.opened = append(f.opened, target)

	return f.failures[target]
}

func TestEnqueueAndNext(t *testing.T) {
	opener := &fakeOpener{
		failures: make(map[string]error),
	}

	manager, err := NewManager(opener, Options{})
	if err != nil {
		t.Fatal(err)
	}

	first, err := manager.Enqueue("https://youtu.be/video1")
	if err != nil {
		t.Fatal(err)
	}

	if first.Status != StatusOpened {
		t.Fatalf("expected opened, got %s", first.Status)
	}

	second, err := manager.Enqueue("https://youtu.be/video2")
	if err != nil {
		t.Fatal(err)
	}

	if second.Status != StatusQueued {
		t.Fatalf("expected queued, got %s", second.Status)
	}

	snapshot := manager.Snapshot()

	if snapshot.Current == nil {
		t.Fatal("expected current item")
	}

	if snapshot.Current.ID != first.ID {
		t.Fatal("unexpected current item")
	}

	if len(snapshot.Queue) != 1 {
		t.Fatalf("expected 1 queued item, got %d", len(snapshot.Queue))
	}

	// Advance to the second video.
	next, err := manager.Next()
	if err != nil {
		t.Fatal(err)
	}

	if next == nil || next.ID != second.ID {
		t.Fatal("expected second video to become current")
	}

	// Advance again. The queue is now empty.
	next, err = manager.Next()
	if err != nil {
		t.Fatal(err)
	}

	if next != nil {
		t.Fatal("expected no next item")
	}

	snapshot = manager.Snapshot()

	if snapshot.Current != nil {
		t.Fatal("expected no current item")
	}

	if len(snapshot.Queue) != 0 {
		t.Fatal("expected empty queue")
	}

	if len(snapshot.History) != 2 {
		t.Fatalf(
			"expected 2 history items, got %d",
			len(snapshot.History),
		)
	}

	if snapshot.History[0].Status != StatusAdvanced {
		t.Fatal("first item should be advanced")
	}

	if snapshot.History[1].Status != StatusAdvanced {
		t.Fatal("second item should be advanced")
	}

	if len(opener.opened) != 2 {
		t.Fatalf("expected 2 browser calls, got %d", len(opener.opened))
	}
}

func TestBrowserOpenFailure(t *testing.T) {
	opener := &fakeOpener{
		failures: map[string]error{
			"https://youtu.be/broken": errors.New("browser failed"),
		},
	}

	manager, err := NewManager(opener, Options{})
	if err != nil {
		t.Fatal(err)
	}

	item, err := manager.Enqueue("https://youtu.be/broken")

	if err == nil {
		t.Fatal("expected browser error")
	}

	if item.Status != StatusFailed {
		t.Fatalf("expected failed, got %s", item.Status)
	}

	snapshot := manager.Snapshot()

	if snapshot.Current != nil {
		t.Fatal("failed item must not become current")
	}

	if len(snapshot.History) != 1 {
		t.Fatal("failed item should be in history")
	}

	if snapshot.History[0].Error != "browser_open_failed" {
		t.Fatal("unexpected error classification")
	}

	// A subsequent item can still be opened.
	item, err = manager.Enqueue("https://youtu.be/working")
	if err != nil {
		t.Fatal(err)
	}

	if item.Status != StatusOpened {
		t.Fatal("expected subsequent item to open successfully")
	}
}

func TestQueueLimit(t *testing.T) {
	opener := &fakeOpener{
		failures: make(map[string]error),
	}

	manager, err := NewManager(
		opener,
		Options{
			MaxQueue:   1,
			MaxHistory: 5,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	// First video becomes current.
	_, err = manager.Enqueue("https://youtu.be/first")
	if err != nil {
		t.Fatal(err)
	}

	// Second video occupies the only pending position.
	_, err = manager.Enqueue("https://youtu.be/second")
	if err != nil {
		t.Fatal(err)
	}

	// Third video must be rejected.
	_, err = manager.Enqueue("https://youtu.be/third")

	if !errors.Is(err, ErrQueueFull) {
		t.Fatalf("expected ErrQueueFull, got %v", err)
	}
}

func TestClearQueue(t *testing.T) {
	opener := &fakeOpener{
		failures: make(map[string]error),
	}

	manager, err := NewManager(opener, Options{})
	if err != nil {
		t.Fatal(err)
	}

	_, _ = manager.Enqueue("https://youtu.be/current")
	_, _ = manager.Enqueue("https://youtu.be/queued1")
	_, _ = manager.Enqueue("https://youtu.be/queued2")

	removed := manager.ClearQueue()

	if removed != 2 {
		t.Fatalf("expected 2 removed items, got %d", removed)
	}

	snapshot := manager.Snapshot()

	if len(snapshot.Queue) != 0 {
		t.Fatal("queue should be empty")
	}

	if snapshot.Current == nil {
		t.Fatal("current item should remain unchanged")
	}
}

func TestNextWithEmptyQueue(t *testing.T) {
	opener := &fakeOpener{
		failures: make(map[string]error),
	}

	manager, err := NewManager(opener, Options{})
	if err != nil {
		t.Fatal(err)
	}

	_, err = manager.Next()

	if !errors.Is(err, ErrQueueEmpty) {
		t.Fatalf("expected ErrQueueEmpty, got %v", err)
	}
}
