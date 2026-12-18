<p align="center"><img src="assets/demo.gif" alt="ARA 1904 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1904 logo" width="120"></p>

# ARA 1904 — Guia de Substituições de Ingredientes

**Troque o ingrediente que falta com a proporção certa — e uma nota honesta de sabor.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1904/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1904 conhece 12 ingredientes comuns e seus substitutos, cada um com proporção, contextos adequados (forno, molho, fritura, tempero), marcas de alérgenos e nota de sabor trilíngue. Informe ingrediente, quantidade, unidade, contexto opcional e marcas a evitar (dairy, egg, gluten, soy, nuts); ele devolve trocas ordenadas e escaladas e entende apelidos em português e espanhol como manteiga ou huevo.

- Cartas de troca: carta original, setas, cartas substitutas
- 12 ingredientes, proporções, contextos, alérgenos, notas trilíngues
- Filtro por marcas a evitar (dairy/egg/gluten/soy/nuts), impulso de contexto
- Apelidos PT/ES aceitos (manteiga, huevo, leche...)
- Trilíngue EN (padrão) / PT / ES, CLI + API JSON local, zero dependências

## Interface

![ARA 1904](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1904 demo
./bin/ara1904 swap exemplo/troca.json
./bin/ara1904 grafico assets/grafico.svg
./bin/ara1904 serve   # http://127.0.0.1:19040
make check
```

## Demo determinística

```text
ARA 1904 — Ingredient Substitution Guide (demo, 2026-12-18)
butter 200 g · context baking · 3 substitutes
1. neutral oil                            use   150.00 g (ratio x0.75) · score 98 · suits baking/frying · moister crumb, less buttery flavor
2. coconut oil                            use   200.00 g (ratio x1.00) · score 90 · suits baking · faint coconut note, firms when cold
3. applesauce                             use   100.00 g (ratio x0.50) · score 72 · suits baking · lighter cakes, add a little extra flour
known ingredients: breadcrumbs, butter, buttermilk, cornstarch, egg, heavy cream, honey, lemon juice, milk, soy sauce, sugar, wheat flour
```

## Exemplo de entrada

[`exemplo/troca.json`](exemplo/troca.json) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1904","porta":19040}` — verificação de saúde |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/swap` | análise principal (corpo JSON) |

## Testes

```bash
make check
```

## Privacidade

Local-first: o servidor escuta só em `127.0.0.1:19040`, sem rede externa, sem CDN, sem telemetria. Seus dados nunca saem da sua máquina.

## Limites honestos

Limites honestos: proporções são regras práticas de cozinha, não garantias — textura, crescimento e sabor mudam, e uma troca que funciona num molho pode falhar num bolo. As marcas de alérgenos cobrem só os substitutos listados e não são conselho médico: se você tem alergia, leia todos os rótulos e procure um profissional. Não substitui nutricionista nem alergologista.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
