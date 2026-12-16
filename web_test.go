package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServidor(t *testing.T) {
	h := novoMux()
	pegar := func(metodo, caminho, corpo string) (int, string) {
		req := httptest.NewRequest(metodo, caminho, strings.NewReader(corpo))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	codigo, corpo := pegar("GET", "/api/health", "")
	if codigo != 200 || !strings.Contains(corpo, `"agente":"ara878"`) || !strings.Contains(corpo, "8780") {
		t.Fatalf("health %d %s", codigo, corpo)
	}
	codigo, corpo = pegar("GET", "/api/demo", "")
	if codigo != 200 || !strings.Contains(corpo, "Marés de Vidro") {
		t.Fatalf("demo %d", codigo)
	}
	codigo, corpo = pegar("GET", "/", "")
	if codigo != 200 || !strings.Contains(corpo, "leque") {
		t.Fatalf("página %d", codigo)
	}
	codigo, corpo = pegar("POST", "/api/booster", `{"semente":878}`)
	if codigo != 200 || !strings.Contains(corpo, "foil") {
		t.Fatalf("booster %d %s", codigo, corpo)
	}
	codigo, corpo = pegar("POST", "/api/analisar", `{"nome":"t","cartas":[{"nome":"a","raridade":"comum","custo":2,"poder":5,"vida":5,"tipo":"x","texto":"y"}]}`)
	if codigo != 200 || !strings.Contains(corpo, "quebrada") {
		t.Fatalf("analisar %d %s", codigo, corpo)
	}
	codigo, _ = pegar("GET", "/nada", "")
	if codigo != http.StatusNotFound {
		t.Fatalf("404 esperado, veio %d", codigo)
	}
}
