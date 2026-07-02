package http

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/Mimist-Illusionard/riskcfg/internal/rules"
)

// Serve starts an http server with certain port and sets of rules in rules.Registry
// only one method allows POST '/check' with form file 'file'
func Serve(r *rules.Registry, port string) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	s := http.Server{
		Addr:         ":" + port,
		ReadTimeout:  time.Second * 5,
		WriteTimeout: time.Second * 5,
		IdleTimeout:  time.Second * 60,
	}

	go func() {
		<-ctx.Done()
		s.Shutdown(context.Background())
	}()

	mux := registerHandlers(r)
	s.Handler = mux

	log.Printf("http server listening on port :%s", port)
	return s.ListenAndServe()
}
