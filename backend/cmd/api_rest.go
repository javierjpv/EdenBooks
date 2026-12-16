package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"sync"

	"github.com/labstack/echo/v4"
)

func startApiRest(
	e *echo.Echo,
	ctx context.Context,
	stop context.CancelFunc,
) *sync.WaitGroup{
	var wg sync.WaitGroup
	ongoingCtx, stopOngoingGracefully := context.WithCancel(context.Background())

	e.Server.Addr = ":6969"
	e.Server.BaseContext = func(_ net.Listener) context.Context {
		return ongoingCtx
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := e.Server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("error en servidor HTTP: %v", err)
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		startShutdown(ctx, stop, e.Server, stopOngoingGracefully)
	}()
	return &wg
}
