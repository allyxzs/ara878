package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestEficienciaEVeredito(t *testing.T) {
	kraken := Carta{Nome: "Kraken de Bolso", Raridade: "comum", Custo: 2, Poder: 5, Vida: 5}
	if kraken.Eficiencia() != 5.0 {
		t.Fatalf("eficiência = %v", kraken.Eficiencia())
	}
	if !strings.HasPrefix(kraken.Veredito(), "quebrada") {
		t.Fatalf("veredito = %s", kraken.Veredito())
	}
	peixe := Carta{Nome: "Peixinho", Raridade: "comum", Custo: 6, Poder: 1, Vida: 1}
	if !strings.HasPrefix(peixe.Veredito(), "fraca") {
		t.Fatalf("veredito = %s", peixe.Veredito())
	}
	justa := Carta{Nome: "Justa", Raridade: "rara", Custo: 4, Poder: 4, Vida: 4}
	if justa.Veredito() != "no ponto" {
		t.Fatalf("veredito = %s", justa.Veredito())
	}
}

func TestAnaliseDoSetDemo(t *testing.T) {
	a := AnalisarSet(SetDemo())
	if a.Total != 14 {
		t.Fatalf("total = %d", a.Total)
	}
	if len(a.PorRaridade) != 4 {
		t.Fatalf("raridades = %d", len(a.PorRaridade))
	}
	nomes := map[string]bool{}
	for _, c := range a.Alertas {
		nomes[c.Nome] = true
	}
	if !nomes["Kraken de Bolso"] || !nomes["Peixinho Dourado"] {
		t.Fatalf("alertas = %v", nomes)
	}
	if !strings.Contains(a.Texto(), "Curva de custo") {
		t.Fatal("texto sem curva")
	}
}

func TestBoosterDeterministicoEComposicao(t *testing.T) {
	s := SetDemo()
	a, err := AbrirBooster(s, 878)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := AbrirBooster(s, 878)
	if len(a) != 15 {
		t.Fatalf("pacote = %d cartas", len(a))
	}
	for i := range a {
		if a[i].Nome != b[i].Nome {
			t.Fatalf("booster não determinístico na posição %d", i)
		}
	}
	contagem := map[string]int{}
	for _, c := range a[:14] {
		contagem[c.Raridade]++
	}
	if contagem["comum"] != 10 || contagem["incomum"] != 3 {
		t.Fatalf("composição = %v", contagem)
	}
	if contagem["rara"]+contagem["mitica"] != 1 {
		t.Fatalf("slot raro = %v", contagem)
	}
	if !strings.HasSuffix(a[14].Nome, "✦ foil") {
		t.Fatalf("foil = %s", a[14].Nome)
	}
	if _, err := AbrirBooster(Set{Nome: "x", Cartas: []Carta{{Nome: "a", Raridade: "comum"}}}, 1); err == nil {
		t.Fatal("set incompleto deveria falhar")
	}
}

func TestCartaSVGEDemoEGrafico(t *testing.T) {
	svg := CartaSVG(SetDemo().Cartas[9])
	if !strings.HasPrefix(svg, "<svg") || !strings.Contains(svg, "Leviatã de Vidro") || !strings.Contains(svg, "7/7") {
		t.Fatal("SVG da carta incompleto")
	}
	if TextoDemo() != TextoDemo() || !strings.Contains(TextoDemo(), "Booster simulado") {
		t.Fatal("demo não determinística")
	}
	if GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "régua de 2,2") {
		t.Fatal("gráfico não determinístico")
	}
}

func TestExemploBateComSetDemo(t *testing.T) {
	dados, err := os.ReadFile("exemplo/set-demo.json")
	if err != nil {
		t.Fatal(err)
	}
	var s Set
	if err := json.Unmarshal(dados, &s); err != nil {
		t.Fatal(err)
	}
	if len(s.Cartas) != len(SetDemo().Cartas) || s.Cartas[0].Nome != SetDemo().Cartas[0].Nome {
		t.Fatal("exemplo diverge do set demo")
	}
}
