package eventbus_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/example/go-event-sourcing-todo/internal/domain"
	"github.com/example/go-event-sourcing-todo/internal/domain/task"
	"github.com/example/go-event-sourcing-todo/internal/infra/eventbus"
)

func TestChannelEventBus(t *testing.T) {
	bus := eventbus.NewChannelEventBus(10, 2)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup
	wg.Add(2)

	receivedEvents := make([]domain.Event, 0)
	var mu sync.Mutex

	handler := eventbus.EventHandlerFunc(func(ctx context.Context, event domain.Event) error {
		mu.Lock()
		receivedEvents = append(receivedEvents, event)
		mu.Unlock()
		wg.Done()
		return nil
	})

	bus.Subscribe(handler)
	bus.Start(ctx)

	evt1 := task.NewTaskCreatedEvent("t-1", 1, "Task 1", "Desc 1")
	evt2 := task.NewTaskCompletedEvent("t-1", 2)

	bus.Publish(evt1)
	bus.Publish(evt2)

	waitChan := make(chan struct{})
	go func() {
		wg.Wait()
		close(waitChan)
	}()

	select {
	case <-waitChan:
		// success
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for events to be processed")
	}

	bus.Stop()

	mu.Lock()
	defer mu.Unlock()
	if len(receivedEvents) != 2 {
		t.Errorf("expected 2 received events, got %d", len(receivedEvents))
	}
}
