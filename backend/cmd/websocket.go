package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"sync"

	chatHandler "github.com/javierjpv/edenBooks/internal/modules/chats/adapters/handlers"
	messageUsecase "github.com/javierjpv/edenBooks/internal/modules/messages/application/usecases"
)

var addr = flag.String("addr", ":8080", "http service address")

func startWebsocket(
	ctx context.Context,
	stop context.CancelFunc,
	messageUsecase *messageUsecase.MessageUseCase,
) *sync.WaitGroup {
	var wg sync.WaitGroup
	flag.Parse()
	hub := chatHandler.NewHub()

	mux := http.NewServeMux()
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		if isShuttingDown.Load() {
			http.Error(w, "Service shutting down", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		chatHandler.ServeWs(hub, w, r, messageUsecase)
	})

	ongoingCtx, stopOngoingGracefully := context.WithCancel(context.Background())

	srv := &http.Server{
		Addr:    ":8080",
		Handler: mux,
		BaseContext: func(_ net.Listener) context.Context {
			return ongoingCtx
		},
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		hub.Run(ongoingCtx)
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		fmt.Printf("Server listening on ws://localhost%s/ws\n", *addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("WS ListenAndServe error: %v", err)
		}

	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		startShutdown(ctx, stop, srv, stopOngoingGracefully)
	}()
	return &wg
}
