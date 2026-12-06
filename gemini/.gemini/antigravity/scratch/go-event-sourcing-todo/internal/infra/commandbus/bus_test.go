package commandbus_test

import (
	"context"
	"errors"
	"testing"

	"github.com/example/go-event-sourcing-todo/internal/domain"
	"github.com/example/go-event-sourcing-todo/internal/infra/commandbus"
)

type mockCommand struct {
	Name string
}

func (m mockCommand) CommandName() string { return m.Name }

func TestCommandBus(t *testing.T) {
	bus := commandbus.NewBus()
	ctx := context.Background()

	executed := false
	handler := commandbus.CommandHandlerFunc(func(ctx context.Context, cmd domain.Command) error {
		executed = true
		return nil
	})

	err := bus.Register("TestCommand", handler)
	if err != nil {
		t.Fatalf("failed to register handler: %v", err)
	}

	// Register duplicate should fail
	err = bus.Register("TestCommand", handler)
	if !errors.Is(err, commandbus.ErrHandlerAlreadyRegistered) {
		t.Fatalf("expected ErrHandlerAlreadyRegistered, got: %v", err)
	}

	// Dispatch registered command
	err = bus.Dispatch(ctx, mockCommand{Name: "TestCommand"})
	if err != nil {
		t.Fatalf("dispatch failed: %v", err)
	}
	if !executed {
		t.Errorf("expected handler to execute")
	}

	// Dispatch unregistered command
	err = bus.Dispatch(ctx, mockCommand{Name: "UnknownCommand"})
	if !errors.Is(err, commandbus.ErrNoHandlerRegistered) {
		t.Fatalf("expected ErrNoHandlerRegistered, got: %v", err)
	}
}
