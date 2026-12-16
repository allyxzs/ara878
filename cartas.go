package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Carta colecionável do set em desenho.
type Carta struct {
	Nome     string `json:"nome"`
	Raridade string `json:"raridade"` // comum, incomum, rara, mitica
	Custo    int    `json:"custo"`
	Poder    int    `json:"poder"`
	Vida     int    `json:"vida"`
	Tipo     string `json:"tipo"`
	Texto    string `json:"texto"`
}

// Set é o arquivo de entrada: um conjunto de cartas em balanceamento.
type Set struct {
	Nome   string  `json:"nome"`
	Cartas []Carta `json:"cartas"`
}

var raridades = []string{"comum", "incomum", "rara", "mitica"}

func corRaridade(r string) string {
	switch strings.ToLower(r) {
	case "incomum":
		return "#7fb069"
	case "rara":
		return "#e8b34b"
	case "mitica":
		return "#c0392b"
	default:
		return "#b8a88a"
	}
}

// Eficiencia: quanto corpo (poder+vida) a carta entrega por ponto de custo.
// A régua clássica de mesa é ~2 de corpo por custo; acima disso, atenção.
func (c Carta) Eficiencia() float64 {
	if c.Custo <= 0 {
		return float64(c.Poder + c.Vida)
	}
	return float64(c.Poder+c.Vida) / float64(c.Custo)
}

// Veredito classifica a carta contra a régua, com folga por raridade:
// rara e mítica podem entregar um pouco mais — é o brilho do booster.
func (c Carta) Veredito() string {
	limite := 2.2
	switch strings.ToLower(c.Raridade) {
	case "incomum":
		limite = 2.4
	case "rara":
		limite = 2.7
	case "mitica":
		limite = 3.0
	}
	e := c.Eficiencia()
	switch {
	case e > limite+0.6:
		return "quebrada — nerfar"
	case e > limite:
		return "forte — vigiar"
	case e < 1.4:
		return "fraca — buffar ou baratear"
	default:
		return "no ponto"
	}
}

type ResumoRaridade struct {
	Raridade        string
	Quantidade      int
	CustoMedio      float64
	EficienciaMedia float64
}

type Analise struct {
	Set         string
	Total       int
	PorRaridade []ResumoRaridade
	Alertas     []Carta
	Curva       map[int]int // custo -> quantidade
}

func AnalisarSet(s Set) Analise {
	a := Analise{Set: s.Nome, Total: len(s.Cartas), Curva: map[int]int{}}
	acum := map[string]*ResumoRaridade{}
	for _, r := range raridades {
		acum[r] = &ResumoRaridade{Raridade: r}
	}
	for _, c := range s.Cartas {
		r := strings.ToLower(c.Raridade)
		if _, ok := acum[r]; !ok {
			acum[r] = &ResumoRaridade{Raridade: r}
		}
		res := acum[r]
		res.Quantidade++
		res.CustoMedio += float64(c.Custo)
		res.EficienciaMedia += c.Eficiencia()
		a.Curva[c.Custo]++
		if strings.HasPrefix(c.Veredito(), "quebrada") || strings.HasPrefix(c.Veredito(), "fraca") {
			a.Alertas = append(a.Alertas, c)
		}
	}
	for _, r := range raridades {
		res := acum[r]
		if res.Quantidade > 0 {
			res.CustoMedio /= float64(res.Quantidade)
			res.EficienciaMedia /= float64(res.Quantidade)
			a.PorRaridade = append(a.PorRaridade, *res)
		}
	}
	sort.Slice(a.Alertas, func(i, j int) bool { return a.Alertas[i].Eficiencia() > a.Alertas[j].Eficiencia() })
	return a
}

func (a Analise) Texto() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Set: %s — %d cartas\n\nPor raridade:\n", a.Set, a.Total)
	for _, r := range a.PorRaridade {
		fmt.Fprintf(&b, "  %-9s %2d cartas · custo médio %.1f · eficiência média %.2f\n",
			r.Raridade, r.Quantidade, r.CustoMedio, r.EficienciaMedia)
	}
	custos := []int{}
	for c := range a.Curva {
		custos = append(custos, c)
	}
	sort.Ints(custos)
	b.WriteString("\nCurva de custo: ")
	partes := []string{}
	for _, c := range custos {
		partes = append(partes, fmt.Sprintf("custo %d ×%d", c, a.Curva[c]))
	}
	b.WriteString(strings.Join(partes, " · ") + "\n")
	if len(a.Alertas) == 0 {
		b.WriteString("\nAlertas de balanceamento: nenhum — o set está redondo.\n")
	} else {
		b.WriteString("\nAlertas de balanceamento:\n")
		for _, c := range a.Alertas {
			fmt.Fprintf(&b, "  %-24s (%s, custo %d, %d/%d) eficiência %.2f → %s\n",
				c.Nome, c.Raridade, c.Custo, c.Poder, c.Vida, c.Eficiencia(), c.Veredito())
		}
	}
	return b.String()
}

// --- booster simulado com semente ---
type rng struct{ estado uint64 }

func novoRng(semente uint64) *rng {
	if semente == 0 {
		semente = 0x9E3779B97F4A7C15
	}
	return &rng{semente}
}
func (r *rng) proximo() uint64 {
	x := r.estado
	x ^= x >> 12
	x ^= x << 25
	x ^= x >> 27
	r.estado = x
	return x * 0x2545F4914F6CDD1D
}
func (r *rng) indice(n int) int { return int(r.proximo() % uint64(n)) }

// AbrirBooster sorteia 15 cartas: 10 comuns, 3 incomuns, 1 rara/mítica
// (1 em 8 é mítica) e 1 foil de qualquer raridade. Mesma semente, mesmo pacote.
func AbrirBooster(s Set, semente uint64) ([]Carta, error) {
	porRaridade := map[string][]Carta{}
	for _, c := range s.Cartas {
		r := strings.ToLower(c.Raridade)
		porRaridade[r] = append(porRaridade[r], c)
	}
	for _, r := range []string{"comum", "incomum", "rara"} {
		if len(porRaridade[r]) == 0 {
			return nil, fmt.Errorf("set sem cartas %s para montar o booster", r)
		}
	}
	r := novoRng(semente)
	pacote := []Carta{}
	sortear := func(raridade string, n int) {
		pool := porRaridade[raridade]
		for i := 0; i < n; i++ {
			pacote = append(pacote, pool[r.indice(len(pool))])
		}
	}
	sortear("comum", 10)
	sortear("incomum", 3)
	if len(porRaridade["mitica"]) > 0 && r.indice(8) == 0 {
		sortear("mitica", 1)
	} else {
		sortear("rara", 1)
	}
	foil := s.Cartas[r.indice(len(s.Cartas))]
	foil.Nome += " ✦ foil"
	pacote = append(pacote, foil)
	return pacote, nil
}

// CartaSVG desenha a carta como SVG (moldura, custo, arte procedural,
// caixa de texto e poder/vida) — pronta para print de protótipo.
func CartaSVG(c Carta) string {
	cor := corRaridade(c.Raridade)
	// arte procedural determinística a partir do nome
	h := 0
	for _, ch := range c.Nome {
		h = h*31 + int(ch)
	}
	formas := strings.Builder{}
	r := novoRng(uint64(h))
	for i := 0; i < 7; i++ {
		x, y := 30+r.indice(180), 80+r.indice(110)
		raio := 10 + r.indice(34)
		fmt.Fprintf(&formas, "<circle cx=\"%d\" cy=\"%d\" r=\"%d\" fill=\"%s\" opacity=\"0.35\"/>", x, y, raio, cor)
	}
	texto := c.Texto
	if texto == "" {
		texto = "—"
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="250" height="350" viewBox="0 0 250 350">
<rect width="250" height="350" rx="16" fill="#221a12"/>
<rect x="10" y="10" width="230" height="330" rx="12" fill="#f3e9d2" stroke="%s" stroke-width="5"/>
<text x="22" y="40" font-family="Georgia,serif" font-size="16" font-weight="bold" fill="#33241a">%s</text>
<circle cx="218" cy="34" r="15" fill="#44583c"/><text x="218" y="40" font-family="monospace" font-size="16" font-weight="bold" text-anchor="middle" fill="#f3e9d2">%d</text>
<rect x="22" y="54" width="206" height="150" fill="#2e2118"/>%s
<text x="22" y="228" font-family="Georgia,serif" font-size="13" font-style="italic" fill="#6b543e">%s · %s</text>
<rect x="22" y="240" width="206" height="66" fill="#fffaf0" stroke="#c9b48a"/>
<text x="32" y="264" font-family="Georgia,serif" font-size="13" fill="#33241a">%s</text>
<rect x="182" y="308" width="46" height="26" rx="6" fill="#221a12"/>
<text x="205" y="326" font-family="monospace" font-size="15" font-weight="bold" text-anchor="middle" fill="#f3e9d2">%d/%d</text>
</svg>
`, cor, escaparXML(c.Nome), c.Custo, formas.String(), escaparXML(c.Tipo), escaparXML(c.Raridade),
		escaparXML(texto), c.Poder, c.Vida)
}

func escaparXML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;")
	return r.Replace(s)
}

func arredonda(v float64) float64 { return math.Round(v*100) / 100 }

func SetDemo() Set {
	return Set{Nome: "Marés de Vidro (demo)", Cartas: []Carta{
		{"Caranguejo de Bolso", "comum", 1, 1, 2, "criatura — caranguejo", "Quando entra, olhe a carta do topo."},
		{"Rede de Pesca Velha", "comum", 2, 0, 4, "artefato", "Criaturas atacantes pagam 1 a mais."},
		{"Gaivota Mensageira", "comum", 2, 2, 1, "criatura — ave", "Voar."},
		{"Faroleiro Aposentado", "comum", 3, 2, 3, "criatura — humano", "No fim do turno, ganhe 1 de vida."},
		{"Onda Teimosa", "comum", 3, 3, 2, "criatura — elemental", "Não pode ser bloqueada por criaturas de custo 1."},
		{"Cais Abandonado", "comum", 4, 3, 4, "criatura — espírito", "—"},
		{"Capitã do Nevoeiro", "incomum", 4, 3, 4, "criatura — pirata", "Outros piratas ganham +1/+0."},
		{"Âncora de Prata", "incomum", 3, 2, 5, "artefato — equipamento", "A criatura equipada tem vigilância."},
		{"Sereia do Porto", "incomum", 5, 4, 4, "criatura — sereia", "Quando canta, vire uma criatura alvo."},
		{"Leviatã de Vidro", "rara", 7, 7, 7, "criatura — leviatã", "Atropelar. Frágil como o nome diz."},
		{"Tempestade Engarrafada", "rara", 5, 5, 3, "criatura — elemental", "Ímpeto."},
		{"A Maré que Lembra", "mitica", 8, 8, 8, "criatura lendária — maré", "Quando entra, devolva tudo ao dono. Quase tudo."},
		{"Peixinho Dourado", "comum", 6, 1, 1, "criatura — peixe", "Brilha. Só brilha."},
		{"Kraken de Bolso", "comum", 2, 5, 5, "criatura — kraken", "Pequeno no nome, enorme no problema."},
	}}
}

func TextoDemo() string {
	s := SetDemo()
	var b strings.Builder
	b.WriteString("ARA 878 · Cartas Colecionáveis — demo (dados fictícios, 2026-12-16)\n\n")
	b.WriteString(AnalisarSet(s).Texto())
	pacote, _ := AbrirBooster(s, 878)
	b.WriteString("\nBooster simulado (semente 878, 15 cartas):\n")
	for i, c := range pacote {
		fmt.Fprintf(&b, "  %2d. %-28s %s · custo %d · %d/%d\n", i+1, c.Nome, c.Raridade, c.Custo, c.Poder, c.Vida)
	}
	return b.String()
}
