// Package live coordinates interactive runs and their HTTP/WebSocket publication.
package live

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"load-balancer/http/contract"
	httpserver "load-balancer/http/server"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/results/recording"
	"load-balancer/internal/results/storage"
)

// Serve starts the HTTP service and owns interactive runs until ctx is canceled.
func Serve(
	ctx context.Context,
	stop context.CancelFunc,
	defaults func() scenariomodels.Scenario,
	initial contract.SimulationConfig,
) error {
	// PostgreSQL has its own lifecycle; neither HTTP nor DES waits for a connection.
	store, err := storage.Open(ctx, os.Getenv("LB_DATABASE_URL"))
	if err != nil {
		return err
	}
	defer store.Close()
	go store.Run()
	manager := recording.NewManager(store)
	writerCtx, cancelWriter := context.WithCancel(ctx)
	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		manager.Run(writerCtx)
	}()
	defer func() {
		cancelWriter()
		<-writerDone
	}()

	// The I/O queue carries requests; only runInteractive owns the model state.
	control := newRunController(ctx)
	publication := &httpserver.Publication{}
	hub := httpserver.NewHub(func(command contract.Envelope, reply func(contract.CommandResultFrame)) error {
		return submitFrontendCommand(control, ctx, command, reply)
	})
	go hub.Run(ctx)
	api := &scenarioAPI{
		defaults:    defaults,
		control:     control,
		publication: publication,
		storage:     store,
		recording:   manager,
	}
	srv := httpserver.NewServer(hub, os.Getenv("LB_HTTP_ADDR"), api)
	listener, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		return err
	}
	go func() {
		if err := srv.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("HTTP server: %v", err)
			stop()
		}
	}()
	defer func() {
		shutdown, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()
	log.Printf("WebSocket server listening on %s/ws; waiting for simulation start", srv.Addr)
	return runInteractive(ctx, initial, hub, control, publication, manager)
}
