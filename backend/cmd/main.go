package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/stripe/stripe-go/v72"
)

func main() {
	// Setup signal context
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	err := godotenv.Load("../.env")
	if err != nil {
		log.Println("No se pudo cargar el archivo .env, asegurarse de que STRIPE_SECRET_KEY esté configurado")
	}

	stripe.Key = os.Getenv("STRIPE_SECRET_KEY")
	if stripe.Key == "" {
		log.Fatal("STRIPE_SECRET_KEY no está definido en el entorno")
	}
	db := startDb()
	cleanupOtel, err := startOtelCollector(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer cleanupOtel()
	wg := startServers(ctx, stop, db)
	wg.Wait()
}
