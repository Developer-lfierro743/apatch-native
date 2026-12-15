package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

var lifecycleContext = context.Background()

func lifecycleCommand(action func() error) error {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer cancel()

	previous := lifecycleContext
	lifecycleContext = ctx

	defer func() {
		lifecycleContext = previous
	}()

	err := action()

	if ctx.Err() != nil {
		return fmt.Errorf(
			"lifecycle monitoring interrupted; "+
				"a submitted runtime request may continue; "+
				"check apn status: %w",
			ctx.Err(),
		)
	}

	return err
}

func lifecycleCancelled(err error) bool {
	return errors.Is(err, context.Canceled)
}
