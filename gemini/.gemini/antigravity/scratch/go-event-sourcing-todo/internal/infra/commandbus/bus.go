package commandbus

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/example/go-event-sourcing-todo/internal/domain"
)

var (
	ErrHandlerAlreadyRegistered = errors.New("handler already registered for command")
	ErrNoHandlerRegistered      = errors.New("no handler registered for command")
)

// CommandHandler handles a specific domain command.
type CommandHandler interface {
	Handle(ctx context.Context, cmd domain.Command) error
}

// CommandHandlerFunc allows using an ordinary function as a CommandHandler.
type CommandHandlerFunc func(ctx context.Context, cmd domain.Command) error

func (f CommandHandlerFunc) Handle(ctx context.Context, cmd domain.Command) error {
	return f(ctx, cmd)
}

// Bus is an in-memory mediator that routes commands to their handlers.
type Bus struct {
	mu       sync.RWMutex
	handlers map[string]CommandHandler
}

// NewBus creates a new in-memory Command Bus.
func NewBus() *Bus {
	return &Bus{
		handlers: make(map[string]CommandHandler),
	}
}

// Register registers a handler for a given command name.
func (b *Bus) Register(commandName string, handler CommandHandler) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if _, exists := b.handlers[commandName]; exists {
		return fmt.Errorf("%w: %s", ErrHandlerAlreadyRegistered, commandName)
	}

	b.handlers[commandName] = handler
	return nil
}

// Dispatch executes the handler registered for the given command.
func (b *Bus) Dispatch(ctx context.Context, cmd domain.Command) error {
	b.mu.RLock()
	handler, exists := b.handlers[cmd.CommandName()]
	b.mu.RUnlock()

	if !exists {
		return fmt.Errorf("%w: %s", ErrNoHandlerRegistered, cmd.CommandName())
	}

	return handler.Handle(ctx, cmd)
}
