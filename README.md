# 🃏 ARA 878 · Cartas Colecionáveis

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo do ARA 878">

**Cartas, raridades e balanceamento — o set inteiro é desenhado e testado na sua máquina, sem nuvem.**

O ARA 878 é a bancada local de quem desenha um card game colecionável: cada carta ganha uma **eficiência** (corpo — poder+vida — por ponto de custo) comparada a uma régua por raridade, o set é resumido por raridade e curva de custo com alertas de cartas quebradas ou fracas, boosters de 15 cartas são simulados **com semente** (mesmo pacote, sempre) e qualquer carta vira um SVG pronto para print de protótipo.

![print da mesa](assets/print.png)

## O que ele faz

- **Régua de eficiência** — comuns até 2,2 de corpo por custo; incomuns 2,4; raras 2,7; míticas 3,0. Acima: "forte" ou "quebrada — nerfar"; abaixo de 1,4: "fraca — buffar ou baratear".
- **Análise do set** — quantidade, custo médio e eficiência média por raridade, curva de custo e lista de alertas ordenada.
- **Booster simulado** — 10 comuns, 3 incomuns, 1 rara (1 em 8 vira mítica) e 1 foil, sorteados com semente auditável.
- **Carta em SVG** — moldura na cor da raridade, custo, arte procedural a partir do nome, caixa de texto e poder/vida.
- **Mesa web** — playmat com as cartas em leque e sleeves coloridos; passe o mouse para levantar uma carta, clique para ver o veredito, rasgue um booster em `127.0.0.1:8780`.

![gráfico](assets/grafico.svg)

## Exemplo (saída real da demo)

```text
$ ./bin/ara878 demo
ARA 878 · Cartas Colecionáveis — demo (dados fictícios, 2026-12-16)

Set: Marés de Vidro (demo) — 14 cartas

Por raridade:
  comum      8 cartas · custo médio 2.9 · eficiência média 2.11
  incomum    3 cartas · custo médio 4.0 · eficiência média 1.89
  rara       2 cartas · custo médio 6.0 · eficiência média 1.80
  mitica     1 cartas · custo médio 8.0 · eficiência média 2.00

Curva de custo: custo 1 ×1 · custo 2 ×3 · custo 3 ×3 · custo 4 ×2 · custo 5 ×2 · custo 6 ×1 · custo 7 ×1 · custo 8 ×1

Alertas de balanceamento:
  Kraken de Bolso          (comum, custo 2, 5/5) eficiência 5.00 → quebrada — nerfar
  Caranguejo de Bolso      (comum, custo 1, 1/2) eficiência 3.00 → quebrada — nerfar
  Peixinho Dourado         (comum, custo 6, 1/1) eficiência 0.33 → fraca — buffar ou baratear

Booster simulado (semente 878, 15 cartas):
   1. Rede de Pesca Velha          comum · custo 2 · 0/4
   …
  14. Tempestade Engarrafada       rara · custo 5 · 5/3
  15. Kraken de Bolso ✦ foil       comum · custo 2 · 5/5
```

## Como rodar

Pré-requisito: Go 1.22+. Zero dependências — só a biblioteca padrão.

```sh
./bin/ara878 demo                            # demonstração determinística
./bin/ara878 analisar exemplo/set-demo.json  # balanceamento do seu set
./bin/ara878 booster --semente 878           # pacote de 15 cartas simulado
./bin/ara878 carta leviatã carta.svg         # desenha a carta em SVG
./bin/ara878 grafico assets/grafico.svg      # gráfico determinístico
./bin/ara878 serve                           # mesa em http://127.0.0.1:8780
make check                                   # testes + gráfico byte a byte
```

O set é um JSON com `nome` e `cartas` (nome, raridade, custo, poder, vida, tipo, texto) — veja `exemplo/set-demo.json`. Raridades: `comum`, `incomum`, `rara`, `mitica`.

## API local

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara878","porta":8780}` |
| `GET /api/demo` | cartas do set demo com eficiência e veredito + análise |
| `POST /api/booster` | `{"semente":878}` (e opcionalmente um `set`) → pacote de 15 |
| `POST /api/analisar` | JSON do set → análise de balanceamento |

## Testes

```sh
go test ./...   # 6 testes: eficiência, análise, booster, SVG/demo/gráfico, exemplo e servidor
```

## Privacidade

Tudo local e privado: o servidor escuta **só em 127.0.0.1**, sem rede externa, sem CDN, sem telemetria e sem log de acesso. Seu set inédito não vaza antes do lançamento.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
