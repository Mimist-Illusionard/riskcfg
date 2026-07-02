package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/Mimist-Illusionard/riskcfg/internal/parser"
	"github.com/Mimist-Illusionard/riskcfg/internal/problem"
	"github.com/Mimist-Illusionard/riskcfg/internal/rules"
)

var ErrNoFile = errors.New("/check: form file not found")
var ErrReadFile = errors.New("/check: form file read failed")
var ErrParseTree = errors.New("/check: tree parse failed")

func registerHandlers(r *rules.Registry) http.Handler {
	mux := http.NewServeMux()
	registry := r

	mux.HandleFunc("POST /check", func(w http.ResponseWriter, r *http.Request) {
		f, _, err := r.FormFile("file")
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": ErrNoFile.Error()})
			return
		}
		defer f.Close()

		b, err := io.ReadAll(f)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": fmt.Sprintf("%v: %v", ErrReadFile.Error(), err.Error())})
			return
		}

		tree, err := parser.ParseBytes(r.Context(), b)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": ErrParseTree.Error()})
			return
		}

		res := problem.ConvertToArray(registry.Check(r.Context(), tree))

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{"problems": res})
	})

	h := logMiddleware(mux)

	return h
}
