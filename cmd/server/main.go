package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httpserver "github.com/example/helios/internal/http"
	"github.com/example/helios/internal/store"
)

func main() {
	db, err := store.Open("file:helios.db?_pragma=busy_timeout(5000)")
	if err != nil { log.Fatal(err) }
	defer db.Close()

	s := httpserver.NewServer(db)

	srv := &http.Server{
		Addr:    ":8080",
		Handler: s,
	}

	go func() {
		log.Printf("listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	log.Printf("shutdown complete")
}
