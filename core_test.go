package main

import "testing"

func TestDemoButterAvoidDairy(t *testing.T) {
	res, err := Swap(DemoRequest())
	if err != nil {
		t.Fatal(err)
	}
	// ghee (dairy) filtered; neutral oil 88+10 baking boost wins
	if len(res.Substitutes) != 3 {
		t.Fatalf("substitutes = %d", len(res.Substitutes))
	}
	best := res.Substitutes[0]
	if best.Name != "neutral oil" || best.Qty != 150 || best.Score != 98 {
		t.Fatalf("best = %+v", best)
	}
	for _, s := range res.Substitutes {
		for _, tag := range s.Tags {
			if tag == "dairy" {
				t.Fatalf("dairy leaked: %+v", s)
			}
		}
		if s.Note.EN == "" || s.Note.PT == "" || s.Note.ES == "" {
			t.Fatalf("note not trilingual: %+v", s)
		}
	}
}

func TestAliasesAndContext(t *testing.T) {
	res, err := Swap(SwapRequest{Ingredient: "manteiga", Qty: 100, Unit: "g", Context: "frying"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Ingredient != "butter" || res.Substitutes[0].Name != "ghee" {
		t.Fatalf("alias/context = %+v", res.Substitutes[0])
	}
	res, err = Swap(SwapRequest{Ingredient: "huevo", Qty: 2, Unit: "un", Avoid: []string{"nuts"}})
	if err != nil || res.Ingredient != "egg" {
		t.Fatalf("huevo = %+v %v", res, err)
	}
}

func TestAvoidGlutenAndErrors(t *testing.T) {
	res, err := Swap(SwapRequest{Ingredient: "cornstarch", Qty: 10, Unit: "g", Avoid: []string{"gluten"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Substitutes) != 2 {
		t.Fatalf("gluten filter = %d", len(res.Substitutes))
	}
	if _, err := Swap(SwapRequest{Ingredient: "truffle", Qty: 1}); err == nil {
		t.Fatal("unknown ingredient should fail")
	}
	if _, err := Swap(SwapRequest{Ingredient: "egg", Qty: 0}); err == nil {
		t.Fatal("qty 0 should fail")
	}
	if len(knownIngredients()) != 12 {
		t.Fatalf("known = %d", len(knownIngredients()))
	}
}

func TestGraficoDeterministic(t *testing.T) {
	res, _ := Swap(DemoRequest())
	if GraficoSVG(res) != GraficoSVG(res) {
		t.Fatal("grafico not deterministic")
	}
}
