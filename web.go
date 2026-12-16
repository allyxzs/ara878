package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Servidor da mesa de cartas: SÓ 127.0.0.1, sem log, no-store.
const portaPadrao = 8780

type cartaJSON struct {
	Carta
	Eficiencia float64 `json:"eficiencia"`
	Veredito   string  `json:"veredito"`
}

func enriquecer(cartas []Carta) []cartaJSON {
	out := make([]cartaJSON, len(cartas))
	for i, c := range cartas {
		out[i] = cartaJSON{c, arredonda(c.Eficiencia()), c.Veredito()}
	}
	return out
}

func responderJSON(w http.ResponseWriter, status int, dados any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(dados)
}

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			responderJSON(w, 404, map[string]any{"ok": false, "erro": "rota não encontrada"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, 200, map[string]any{"ok": true, "agente": "ara878", "porta": portaPadrao})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		s := SetDemo()
		responderJSON(w, 200, map[string]any{
			"ok": true, "set": s.Nome, "cartas": enriquecer(s.Cartas),
			"analise": AnalisarSet(s).Texto(), "demo": TextoDemo(),
		})
	})
	mux.HandleFunc("/api/booster", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			responderJSON(w, 405, map[string]any{"ok": false, "erro": "use POST"})
			return
		}
		var corpo struct {
			Semente uint64 `json:"semente"`
			Set     *Set   `json:"set"`
		}
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 512*1024)).Decode(&corpo)
		s := SetDemo()
		if corpo.Set != nil && len(corpo.Set.Cartas) > 0 {
			s = *corpo.Set
		}
		pacote, err := AbrirBooster(s, corpo.Semente)
		if err != nil {
			responderJSON(w, 400, map[string]any{"ok": false, "erro": err.Error()})
			return
		}
		responderJSON(w, 200, map[string]any{"ok": true, "pacote": enriquecer(pacote)})
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			responderJSON(w, 405, map[string]any{"ok": false, "erro": "use POST"})
			return
		}
		var s Set
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 512*1024)).Decode(&s); err != nil || len(s.Cartas) == 0 {
			responderJSON(w, 400, map[string]any{"ok": false, "erro": "envie um set JSON com cartas"})
			return
		}
		responderJSON(w, 200, map[string]any{"ok": true, "analise": AnalisarSet(s).Texto(), "cartas": enriquecer(s.Cartas)})
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'none'")
		mux.ServeHTTP(w, r)
	})
}

func servir(porta int) error {
	srv := &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", porta),
		Handler:           novoMux(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	fmt.Printf("ARA 878 — mesa posta em http://127.0.0.1:%d (só nesta máquina; Ctrl+C recolhe as cartas)\n", porta)
	return srv.ListenAndServe()
}
