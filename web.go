package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const porta = 15120

func serve() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" { http.NotFound(w, r); return }
		w.Header().Set("Content-Type", "text/html; charset=utf-8"); fmt.Fprint(w, pagina)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"ok":true,"agente":"ara1512","porta":%d}`, porta)
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json"); _ = json.NewEncoder(w).Encode(demoResult())
	})
	mux.HandleFunc("/api/vault", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost { http.Error(w, "POST only", 405); return }
		var in Input
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil { http.Error(w, err.Error(), 400); return }
		res, err := analyze(in); if err != nil { http.Error(w, err.Error(), 400); return }
		w.Header().Set("Content-Type", "application/json"); _ = json.NewEncoder(w).Encode(res)
	})
	fmt.Printf("ARA 1512 at http://127.0.0.1:%d (local only)\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), mux)
}
