<p align="center"><img src="assets/demo.gif" alt="ARA 1904 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1904 logo" width="120"></p>

# ARA 1904 — Guía de Sustituciones de Ingredientes

**Cambia el ingrediente que falta con la proporción correcta — y una nota honesta de sabor.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1904/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1904 conoce 12 ingredientes comunes y sus sustitutos, cada uno con proporción, contextos adecuados (horno, salsa, fritura, aderezo), marcas de alérgenos y nota de sabor trilingüe. Indica ingrediente, cantidad, unidad, un contexto opcional y marcas a evitar (dairy, egg, gluten, soy, nuts); devuelve cambios ordenados y escalados y entiende alias en portugués y español como manteiga o huevo.

- Cartas de cambio: carta original, flechas, cartas sustitutas
- 12 ingredientes, proporciones, contextos, alérgenos, notas trilingües
- Filtro por marcas a evitar (dairy/egg/gluten/soy/nuts), impulso de contexto
- Alias PT/ES aceptados (manteiga, huevo, leche...)
- Trilingüe EN (predeterminado) / PT / ES, CLI + API JSON local, cero dependencias

## Interfaz

![ARA 1904](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1904 demo
./bin/ara1904 swap exemplo/troca.json
./bin/ara1904 grafico assets/grafico.svg
./bin/ara1904 serve   # http://127.0.0.1:19040
make check
```

## Demo determinista

```text
ARA 1904 — Ingredient Substitution Guide (demo, 2026-12-18)
butter 200 g · context baking · 3 substitutes
1. neutral oil                            use   150.00 g (ratio x0.75) · score 98 · suits baking/frying · moister crumb, less buttery flavor
2. coconut oil                            use   200.00 g (ratio x1.00) · score 90 · suits baking · faint coconut note, firms when cold
3. applesauce                             use   100.00 g (ratio x0.50) · score 72 · suits baking · lighter cakes, add a little extra flour
known ingredients: breadcrumbs, butter, buttermilk, cornstarch, egg, heavy cream, honey, lemon juice, milk, soy sauce, sugar, wheat flour
```

## Ejemplo de entrada

[`exemplo/troca.json`](exemplo/troca.json) — datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1904","porta":19040}` — comprobación de salud |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/swap` | análisis principal (cuerpo JSON) |

## Pruebas

```bash
make check
```

## Privacidad

Local-first: el servidor escucha solo en `127.0.0.1:19040`, sin red externa, sin CDN, sin telemetría. Tus datos nunca salen de tu máquina.

## Límites honestos

Límites honestos: las proporciones son reglas prácticas de cocina, no garantías: la textura, el levado y el sabor cambian, y un cambio que funciona en una salsa puede fallar en un pastel. Las marcas de alérgenos cubren solo los sustitutos listados y no son consejo médico: si tienes alergia, lee todas las etiquetas y consulta a un profesional. No sustituye a un dietista ni alergólogo.

## Licencia

MIT — Copyright (c) 2026 allyxzs. Ver [LICENSE](LICENSE).
