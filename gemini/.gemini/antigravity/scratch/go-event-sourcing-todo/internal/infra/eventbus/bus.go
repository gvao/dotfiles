package eventbus

import (
	"context"
	"log"
	"sync"

	"github.com/example/go-event-sourcing-todo/internal/domain"
)

// EventHandler defines the contract for responding to domain events.
type EventHandler interface {
	Handle(ctx context.Context, event domain.Event) error
}

// EventHandlerFunc helper
type EventHandlerFunc func(ctx context.Context, event domain.Event) error

func (f EventHandlerFunc) Handle(ctx context.Context, event domain.Event) error {
	return f(ctx, event)
}

// EventBus represents an asynchronous event publisher and dispatcher.
type EventBus interface {
	Publish(event domain.Event)
	Subscribe(handler EventHandler)
	Start(ctx context.Context)
	Stop()
}

// ChannelEventBus implements EventBus using Go channels and worker goroutines.
type ChannelEventBus struct {
	mu          sync.RWMutex
	handlers    []EventHandler
	eventChan   chan domain.Event
	bufferSize  int
	workerCount int
	wg          sync.WaitGroup
	ctx         context.Context
	cancel      context.CancelFunc
}

// NewChannelEventBus creates a new asynchronous channel-based event bus.
func NewChannelEventBus(bufferSize, workerCount int) *ChannelEventBus {
	if bufferSize <= 0 {
		bufferSize = 100
	}
	if workerCount <= 0 {
		workerCount = 2
	}

	return &ChannelEventBus{
		handlers:    make([]EventHandler, 0),
		eventChan:   make(chan domain.Event, bufferSize),
		bufferSize:  bufferSize,
		workerCount: workerCount,
	}
}

// Subscribe adds an event handler.
func (b *ChannelEventBus) Subscribe(handler EventHandler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers = append(b.handlers, handler)
}

// Start launches the background worker goroutines.
func (b *ChannelEventBus) Start(parentCtx context.Context) {
	b.ctx, b.cancel = context.WithCancel(parentCtx)

	for i := 0; i < b.workerCount; i++ {
		b.wg.Add(1)
		go b.worker()
	}
}

func (b *ChannelEventBus) worker() {
	defer b.wg.Done()

	for {
		select {
		case <-b.ctx.Done():
			// Drain remaining events in channel before terminating
			for {
				select {
				case event := <-b.eventChan:
					b.dispatch(event)
				default:
					return
				}
			}
		case event, ok := <-b.eventChan:
			if !ok {
				return
			}
			b.dispatch(event)
		}
	}
}

func (b *ChannelEventBus) dispatch(event domain.Event) {
	b.mu.RLock()
	handlers := make([]EventHandler, len(b.handlers))
	copy(handlers, b.handlers)
	b.mu.RUnlock()

	for _, handler := range handlers {
		if err := handler.Handle(b.ctx, event); err != nil {
			log.Printf("[EventBus] Error in projection handler for event %s (AggID: %s, Ver: %d): %v",
				event.EventType(), event.AggregateID(), event.Version(), err)
		}
	}
}

// Publish queues an event to be processed asynchronously.
func (b *ChannelEventBus) Publish(event domain.Event) {
	b.eventChan <- event
}

// Stop waits for pending events to process and shuts down workers.
func (b *ChannelEventBus) Stop() {
	if b.cancel != nil {
		b.cancel()
	}
	close(b.eventChan)
	b.wg.Wait()
}
