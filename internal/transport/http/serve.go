package http

import (
	"log"
	"net/http"
	"time"

	"github.com/Mimist-Illusionard/riskcfg/internal/rules"
)

// Serve starts an http server with certain port and sets of rules in rules.Registry
// only one method allows POST '/check' with form file 'file'
func Serve(r *rules.Registry, port string) error {
	s := http.Server{
		Addr:         ":" + port,
		ReadTimeout:  time.Second * 5,
		WriteTimeout: time.Second * 5,
		IdleTimeout:  time.Second * 60,
	}

	mux := registerHandlers(r)
	s.Handler = mux

	log.Printf("http server listening on port :%s", port)
	return s.ListenAndServe()
}
