package main

import (
	"context"
	"log"
	"net/http"
	"sync/atomic"
	"time"
)

const (
	_shutdownPeriod      = 15 * time.Second
	_shutdownHardPeriod  = 3 * time.Second
	_readinessDrainDelay = 5 * time.Second
)

var isShuttingDown atomic.Bool

func startShutdown(
	ctx context.Context,
	stop context.CancelFunc,
	httpSrv *http.Server,
	stopOngoingGracefully context.CancelFunc,
) {
	<-ctx.Done()
	stop()
	isShuttingDown.Store(true)
	log.Println("Received shutdown signal, shutting down.", httpSrv.Addr)

	time.Sleep(_readinessDrainDelay)
	log.Println("Readiness check propagated, now waiting for ongoing requests to finish.", httpSrv.Addr)

	shutdownCtx, cancel := context.WithTimeout(context.Background(), _shutdownPeriod)
	defer cancel()
	// when httpSrv.Shutdown is executed, it will wait 15 seconds for pending conexions
	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		//the will bean extra time if httpSrv.Shutdown fails
		log.Printf("HTTP shutdown error: %v; waiting for forced cancellation.", httpSrv.Addr, err)
		time.Sleep(_shutdownHardPeriod)
	}

	stopOngoingGracefully()
	log.Println("Server shut down.", httpSrv.Addr)
}
