package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func uso() {
	fmt.Println(`ARA 878 · Cartas Colecionáveis — cartas, raridades e balanceamento (local, sem nuvem)

Uso:
  ara878 demo                          demonstração determinística
  ara878 analisar <set.json>           balanceamento do set
  ara878 booster [--semente N] [set.json]  pacote de 15 cartas simulado
  ara878 carta <nome> [arquivo.svg]    desenha a carta do set demo em SVG
  ara878 grafico [arquivo.svg]         gráfico determinístico
  ara878 serve [--porta N]             mesa web em 127.0.0.1:8780
  ara878 --version`)
}

func lerSet(caminho string) (Set, error) {
	dados, err := os.ReadFile(caminho)
	if err != nil {
		return Set{}, err
	}
	var s Set
	if err := json.Unmarshal(dados, &s); err != nil {
		return Set{}, fmt.Errorf("JSON inválido: %w", err)
	}
	if len(s.Cartas) == 0 {
		return Set{}, fmt.Errorf("set sem cartas")
	}
	return s, nil
}

func flagValor(args []string, nome string) (string, bool) {
	for i := 0; i+1 < len(args); i++ {
		if args[i] == nome {
			return args[i+1], true
		}
	}
	return "", false
}

func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "-V":
		fmt.Println("ara878 1.0.0")
	case "--help", "-h", "ajuda":
		uso()
	case "demo":
		fmt.Print(TextoDemo())
	case "analisar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "uso: ara878 analisar <set.json>")
			os.Exit(1)
		}
		s, err := lerSet(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		fmt.Print(AnalisarSet(s).Texto())
	case "booster":
		semente := uint64(878)
		if v, ok := flagValor(args, "--semente"); ok {
			semente, _ = strconv.ParseUint(v, 10, 64)
		}
		s := SetDemo()
		for _, a := range args[1:] {
			if strings.HasSuffix(a, ".json") {
				var err error
				if s, err = lerSet(a); err != nil {
					fmt.Fprintln(os.Stderr, "erro:", err)
					os.Exit(1)
				}
			}
		}
		pacote, err := AbrirBooster(s, semente)
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		fmt.Printf("Booster de %s (semente %d):\n", s.Nome, semente)
		for i, c := range pacote {
			fmt.Printf("  %2d. %-28s %s · custo %d · %d/%d\n", i+1, c.Nome, c.Raridade, c.Custo, c.Poder, c.Vida)
		}
	case "carta":
		nome := ""
		if len(args) > 1 {
			nome = strings.ToLower(args[1])
		}
		for _, c := range SetDemo().Cartas {
			if nome == "" || strings.Contains(strings.ToLower(c.Nome), nome) {
				svg := CartaSVG(c)
				if len(args) > 2 {
					if err := os.WriteFile(args[2], []byte(svg), 0o644); err != nil {
						fmt.Fprintln(os.Stderr, "erro:", err)
						os.Exit(1)
					}
					fmt.Printf("carta %s gravada em %s\n", c.Nome, args[2])
				} else {
					fmt.Print(svg)
				}
				return
			}
		}
		fmt.Fprintln(os.Stderr, "carta não encontrada no set demo:", args[1])
		os.Exit(1)
	case "grafico":
		svg := GraficoSVG()
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, "erro:", err)
				os.Exit(1)
			}
			fmt.Println("gráfico gravado em", args[1])
		} else {
			fmt.Print(svg)
		}
	case "serve":
		porta := 8780
		if v, ok := flagValor(args, "--porta"); ok {
			porta, _ = strconv.Atoi(v)
		}
		if err := servir(porta); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "comando desconhecido:", cmd)
		uso()
		os.Exit(1)
	}
}
