package main

import (
	"fmt"
	"sort"
	"strings"
)

// GraficoSVG: eficiência (corpo por custo) de cada carta do set demo,
// ordenada, com a régua de 2,2 marcada — determinístico byte a byte.
func GraficoSVG() string {
	s := SetDemo()
	cartas := append([]Carta{}, s.Cartas...)
	sort.Slice(cartas, func(i, j int) bool { return cartas[i].Eficiencia() > cartas[j].Eficiencia() })
	var b strings.Builder
	b.WriteString("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"820\" height=\"520\" viewBox=\"0 0 820 520\">\n")
	b.WriteString("<rect width=\"100%\" height=\"100%\" fill=\"#f3e9d2\"/>\n")
	b.WriteString("<text x=\"40\" y=\"42\" font-family=\"Georgia,serif\" font-size=\"22\" font-weight=\"bold\" fill=\"#33241a\">ARA 878 · Cartas Colecionáveis — eficiência do set Marés de Vidro</text>\n")
	b.WriteString("<text x=\"40\" y=\"66\" font-family=\"Georgia,serif\" font-size=\"13\" fill=\"#6b543e\">corpo (poder+vida) por ponto de custo · a linha é a régua de 2,2 das comuns</text>\n")
	maximo := 5.0
	x0, largura := 250.0, 430.0
	regua := x0 + largura*2.2/maximo
	for i, c := range cartas {
		y := 92 + i*29
		w := largura * c.Eficiencia() / maximo
		fmt.Fprintf(&b, "<text x=\"240\" y=\"%d\" font-family=\"Georgia,serif\" font-size=\"12.5\" text-anchor=\"end\" fill=\"#33241a\">%s</text>\n", y+13, escaparXML(c.Nome))
		fmt.Fprintf(&b, "<rect x=\"%.0f\" y=\"%d\" width=\"%.0f\" height=\"18\" fill=\"%s\" stroke=\"#33241a\"/>\n", x0, y, w, corRaridade(c.Raridade))
		fmt.Fprintf(&b, "<text x=\"%.0f\" y=\"%d\" font-family=\"monospace\" font-size=\"11.5\" fill=\"#33241a\">%.2f · %s</text>\n", x0+w+8, y+13, c.Eficiencia(), c.Veredito())
	}
	fmt.Fprintf(&b, "<line x1=\"%.0f\" y1=\"84\" x2=\"%.0f\" y2=\"%d\" stroke=\"#8a3324\" stroke-width=\"2\" stroke-dasharray=\"5 4\"/>\n", regua, regua, 92+len(cartas)*29)
	b.WriteString("<text x=\"40\" y=\"505\" font-family=\"Georgia,serif\" font-size=\"13\" font-style=\"italic\" fill=\"#6b543e\">o Kraken de Bolso estourou a régua; o Peixinho Dourado pede buff — é para isso que serve o gráfico</text>\n")
	b.WriteString("</svg>\n")
	return b.String()
}
