package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Ingredient Substitution Guide: ranked swaps with ratios, contexts,
// allergen tags and trilingual flavor notes for 12 common ingredients.

type SwapRequest struct {
	Ingredient string   `json:"ingredient"`
	Qty        float64  `json:"qty"`
	Unit       string   `json:"unit"`
	Context    string   `json:"context"`
	Avoid      []string `json:"avoid"`
}

type Note struct {
	EN string `json:"en"`
	PT string `json:"pt"`
	ES string `json:"es"`
}

type Substitute struct {
	Name     string   `json:"name"`
	Ratio    float64  `json:"ratio"`
	Qty      float64  `json:"qty"`
	Unit     string   `json:"unit"`
	Score    int      `json:"score"`
	Contexts []string `json:"contexts"`
	Tags     []string `json:"tags"`
	Note     Note     `json:"note"`
}

type SwapResult struct {
	Ingredient  string       `json:"ingredient"`
	Qty         float64      `json:"qty"`
	Unit        string       `json:"unit"`
	Context     string       `json:"context"`
	Substitutes []Substitute `json:"substitutes"`
	Known       []string     `json:"known"`
}

type subDef struct {
	name     string
	ratio    float64
	score    int
	contexts []string
	tags     []string
	note     Note
}

func note(en, pt, es string) Note { return Note{en, pt, es} }

var catalog = map[string][]subDef{
	"butter": {
		{"neutral oil", 0.75, 88, []string{"baking", "frying"}, nil,
			note("moister crumb, less buttery flavor", "miolo mais úmido, menos sabor de manteiga", "miga más húmeda, menos sabor a mantequilla")},
		{"ghee", 1.0, 92, []string{"frying", "sauce"}, []string{"dairy"},
			note("nutty, higher smoke point", "amendoado, ponto de fumaça maior", "a nuez, punto de humo mayor")},
		{"coconut oil", 1.0, 80, []string{"baking"}, nil,
			note("faint coconut note, firms when cold", "leve nota de coco, firma no frio", "leve nota de coco, se afirma en frío")},
		{"applesauce", 0.5, 62, []string{"baking"}, nil,
			note("lighter cakes, add a little extra flour", "bolos mais leves, junte um pouco mais de farinha", "pasteles más ligeros, añade algo más de harina")},
	},
	"egg": {
		{"flax egg (1 tbsp flax + 3 tbsp water)", 1.0, 84, []string{"baking"}, nil,
			note("binds well, denser crumb", "liga bem, miolo mais denso", "liga bien, miga más densa")},
		{"mashed banana (1/2 per egg)", 0.5, 76, []string{"baking"}, nil,
			note("sweet banana flavor, reduce sugar", "sabor doce de banana, reduza o açúcar", "sabor dulce a plátano, reduce el azúcar")},
		{"aquafaba (3 tbsp per egg)", 3.0, 82, []string{"baking", "sauce"}, nil,
			note("whips like egg white, neutral taste", "bate como clara, sabor neutro", "bate como clara, sabor neutro")},
	},
	"milk": {
		{"oat milk", 1.0, 90, []string{"baking", "sauce", "drink"}, nil,
			note("creamy, slightly sweet", "cremoso, levemente doce", "cremoso, ligeramente dulce")},
		{"soy milk", 1.0, 86, []string{"baking", "sauce"}, []string{"soy"},
			note("closest protein, curdles with acid/heat", "proteína mais próxima, talha com ácido/calor", "proteína más cercana, se corta con ácido/calor")},
		{"water + 1 tsp oil", 1.0, 60, []string{"baking"}, nil,
			note("works in breads, less rich", "funciona em pães, menos rico", "funciona en panes, menos rico")},
	},
	"wheat flour": {
		{"oat flour", 1.0, 78, []string{"baking"}, nil,
			note("tender, no gluten structure", "macio, sem estrutura de glúten", "tierno, sin estructura de gluten")},
		{"rice flour", 1.0, 74, []string{"baking", "frying"}, nil,
			note("crisp coatings, gritty in cakes alone", "coberturas crocantes, arenoso sozinho em bolos", "coberturas crujientes, arenoso solo en pasteles")},
		{"almond flour", 1.0, 80, []string{"baking"}, []string{"nuts"},
			note("rich and moist, browns faster", "rico e úmido, doura mais rápido", "rico y húmedo, se dora más rápido")},
	},
	"sugar": {
		{"honey", 0.75, 84, []string{"baking", "drink"}, nil,
			note("reduce other liquids by 1/4", "reduza outros líquidos em 1/4", "reduce otros líquidos en 1/4")},
		{"brown sugar", 1.0, 95, []string{"baking", "sauce"}, nil,
			note("deeper caramel flavor, moister", "caramelo mais profundo, mais úmido", "caramelo más profundo, más húmedo")},
		{"mashed dates", 1.0, 70, []string{"baking"}, nil,
			note("fruity sweetness, darker crumb", "doçura frutada, miolo mais escuro", "dulzor afrutado, miga más oscura")},
	},
	"lemon juice": {
		{"lime juice", 1.0, 94, []string{"dressing", "sauce", "drink"}, nil,
			note("sharper, greener aroma", "mais ácido, aroma mais verde", "más ácido, aroma más verde")},
		{"white wine vinegar", 0.5, 76, []string{"dressing", "sauce"}, nil,
			note("use half, harsher acidity", "use metade, acidez mais agressiva", "usa la mitad, acidez más agresiva")},
		{"orange juice + zest", 1.0, 68, []string{"dressing", "baking"}, nil,
			note("sweeter, less bright", "mais doce, menos vibrante", "más dulce, menos vibrante")},
	},
	"buttermilk": {
		{"milk + 1 tbsp lemon per cup", 1.0, 90, []string{"baking"}, []string{"dairy"},
			note("rest 10 min to curdle slightly", "descanse 10 min para talhar levemente", "reposa 10 min para que se corte un poco")},
		{"plain yogurt thinned with milk", 1.0, 88, []string{"baking", "sauce"}, []string{"dairy"},
			note("tangier, thicker batter", "mais azedo, massa mais grossa", "más ácido, masa más espesa")},
		{"oat milk + 1 tbsp vinegar per cup", 1.0, 80, []string{"baking"}, nil,
			note("dairy-free curdle, mild flavor", "talha sem laticínios, sabor suave", "se corta sin lácteos, sabor suave")},
	},
	"heavy cream": {
		{"coconut cream", 1.0, 85, []string{"sauce", "baking"}, nil,
			note("rich, faint coconut; whips when chilled", "rico, leve coco; bate gelado", "rico, leve coco; bate frío")},
		{"milk + butter (3:1)", 1.0, 82, []string{"sauce", "baking"}, []string{"dairy"},
			note("will not whip, fine for sauces", "não bate chantilly, ótimo em molhos", "no bate, bien para salsas")},
		{"cashew cream", 1.0, 78, []string{"sauce"}, []string{"nuts"},
			note("silky, neutral-nutty", "sedoso, amendoado neutro", "sedoso, a nuez neutro")},
	},
	"honey": {
		{"maple syrup", 1.0, 90, []string{"baking", "dressing", "drink"}, nil,
			note("thinner, woodsy sweetness", "mais fino, doçura amadeirada", "más fino, dulzor amaderado")},
		{"sugar + water (1:1 syrup)", 1.0, 80, []string{"baking", "drink"}, nil,
			note("neutral sweetness, no floral note", "doçura neutra, sem nota floral", "dulzor neutro, sin nota floral")},
		{"agave syrup", 0.75, 84, []string{"drink", "dressing"}, nil,
			note("sweeter per spoon, very neutral", "mais doce por colher, bem neutro", "más dulce por cucharada, muy neutro")},
	},
	"soy sauce": {
		{"tamari", 1.0, 93, []string{"sauce", "dressing"}, []string{"soy"},
			note("richer, usually gluten-free (check label)", "mais rico, geralmente sem glúten (veja o rótulo)", "más rico, suele ser sin gluten (revisa la etiqueta)")},
		{"coconut aminos", 1.0, 80, []string{"sauce", "dressing"}, nil,
			note("sweeter, less salty", "mais doce, menos salgado", "más dulce, menos salado")},
		{"salt + mushroom broth", 0.5, 62, []string{"sauce"}, nil,
			note("umami without soy, adjust salt", "umami sem soja, ajuste o sal", "umami sin soja, ajusta la sal")},
	},
	"breadcrumbs": {
		{"crushed cornflakes", 1.0, 84, []string{"frying", "baking"}, nil,
			note("extra crunchy coating", "cobertura extra crocante", "cobertura extra crujiente")},
		{"oat flour / ground oats", 1.0, 76, []string{"frying", "baking"}, nil,
			note("softer crust, binds meatballs", "crosta mais macia, liga almôndegas", "corteza más suave, liga albóndigas")},
		{"crushed nuts", 1.0, 78, []string{"frying"}, []string{"nuts"},
			note("rich crust, watch browning", "crosta rica, cuide o dourado", "corteza rica, vigila el dorado")},
	},
	"cornstarch": {
		{"potato starch", 1.0, 90, []string{"sauce", "baking"}, nil,
			note("glossier sauces, do not boil hard", "molhos mais brilhantes, não ferva forte", "salsas más brillantes, no hiervas fuerte")},
		{"wheat flour", 2.0, 78, []string{"sauce"}, []string{"gluten"},
			note("use double, cook out raw taste", "use o dobro, cozinhe o gosto cru", "usa el doble, cocina el sabor crudo")},
		{"arrowroot", 1.0, 86, []string{"sauce"}, nil,
			note("clear gel, weakens with dairy/acid", "gel claro, enfraquece com laticínios/ácido", "gel claro, se debilita con lácteos/ácido")},
	},
}

var aliases = map[string]string{
	"manteiga": "butter", "mantequilla": "butter",
	"ovo": "egg", "ovos": "egg", "huevo": "egg", "huevos": "egg",
	"leite": "milk", "leche": "milk",
	"farinha de trigo": "wheat flour", "harina de trigo": "wheat flour", "flour": "wheat flour",
	"acucar": "sugar", "açúcar": "sugar", "azucar": "sugar", "azúcar": "sugar",
	"suco de limao": "lemon juice", "jugo de limon": "lemon juice",
	"leitelho": "buttermilk", "suero de leche": "buttermilk",
	"creme de leite": "heavy cream", "nata": "heavy cream",
	"mel": "honey", "miel": "honey",
	"molho de soja": "soy sauce", "shoyu": "soy sauce", "salsa de soja": "soy sauce",
	"farinha de rosca": "breadcrumbs", "pan rallado": "breadcrumbs",
	"amido de milho": "cornstarch", "maizena": "cornstarch", "almidon de maiz": "cornstarch",
}

func knownIngredients() []string {
	known := make([]string, 0, len(catalog))
	for k := range catalog {
		known = append(known, k)
	}
	sort.Strings(known)
	return known
}

func Swap(req SwapRequest) (SwapResult, error) {
	key := strings.ToLower(strings.TrimSpace(req.Ingredient))
	if alias, ok := aliases[key]; ok {
		key = alias
	}
	defs, ok := catalog[key]
	if !ok {
		return SwapResult{}, fmt.Errorf("unknown ingredient %q; known: %s",
			req.Ingredient, strings.Join(knownIngredients(), ", "))
	}
	if req.Qty <= 0 {
		return SwapResult{}, fmt.Errorf("qty must be > 0")
	}
	unit := strings.TrimSpace(req.Unit)
	if unit == "" {
		unit = "un"
	}
	avoid := map[string]bool{}
	for _, a := range req.Avoid {
		avoid[strings.ToLower(strings.TrimSpace(a))] = true
	}
	ctx := strings.ToLower(strings.TrimSpace(req.Context))
	res := SwapResult{Ingredient: key, Qty: req.Qty, Unit: unit, Context: ctx,
		Substitutes: []Substitute{}, Known: knownIngredients()}
	for _, d := range defs {
		blocked := false
		for _, tag := range d.tags {
			if avoid[tag] {
				blocked = true
			}
		}
		if blocked {
			continue
		}
		score := d.score
		for _, c := range d.contexts {
			if ctx != "" && c == ctx {
				score += 10
			}
		}
		tags := d.tags
		if tags == nil {
			tags = []string{}
		}
		res.Substitutes = append(res.Substitutes, Substitute{
			Name: d.name, Ratio: d.ratio,
			Qty: math.Round(req.Qty*d.ratio*100) / 100, Unit: unit,
			Score: score, Contexts: d.contexts, Tags: tags, Note: d.note,
		})
	}
	sort.SliceStable(res.Substitutes, func(i, j int) bool {
		return res.Substitutes[i].Score > res.Substitutes[j].Score
	})
	return res, nil
}

func DemoRequest() SwapRequest {
	return SwapRequest{Ingredient: "butter", Qty: 200, Unit: "g",
		Context: "baking", Avoid: []string{"dairy"}}
}
