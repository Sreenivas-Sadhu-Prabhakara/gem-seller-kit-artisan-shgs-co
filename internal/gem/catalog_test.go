package gem

import (
	"bytes"
	"strings"
	"testing"
)

func sheetCat() Category {
	return Category{ID: "c1", Name: "Handloom cotton bed sheet (made up for this test)", Craft: "handloom", Source: "test",
		Params: []SpecParam{
			{Name: "Length", Kind: KindNumber, Unit: "cm", Mandatory: true},
			{Name: "Weave", Kind: KindChoice, Choices: []string{"Plain", "Twill", "Dobby"}, Mandatory: true},
			{Name: "Colour", Kind: KindText},
		}}
}

func readyProduct() Product {
	return Product{ID: "p1", CategoryID: "c1", Title: "Sheet", HSN: "63041910", MRPPaise: 1200_00, OfferPaise: 1000_00,
		Unit: "piece", Stock: 40, Origin: "India", LocalBP: ptr(10000),
		Values: map[string]string{"Length": "250", "Weave": "plain", "Colour": "indigo"}}
}

func TestReadyProduct(t *testing.T) {
	c := sheetCat()
	if issues := Check(readyProduct(), &c); !Ready(issues) {
		t.Fatalf("issues: %+v", issues)
	}
}

// Way to mislead 3: a category with no parameters loaded must never make a
// product read as ready, however complete the common fields are.
func TestEmptyCategoryNeverReady(t *testing.T) {
	c := sheetCat()
	c.Params = nil
	p := readyProduct()
	if Ready(Check(p, &c)) {
		t.Fatal("product reads ready against a category with no parameters")
	}
	if Ready(Check(p, nil)) {
		t.Fatal("product reads ready with its category gone")
	}
}

func TestCheckFindsEachProblem(t *testing.T) {
	c := sheetCat()
	cases := map[string]func(p *Product){
		"offer above MRP":    func(p *Product) { p.OfferPaise = 1300_00 },
		"no MRP":             func(p *Product) { p.MRPPaise = 0 },
		"bad HSN":            func(p *Product) { p.HSN = "63041" },
		"no origin":          func(p *Product) { p.Origin = "" },
		"no local content":   func(p *Product) { p.LocalBP = nil },
		"mandatory blank":    func(p *Product) { delete(p.Values, "Length") },
		"decimal comma":      func(p *Product) { p.Values["Length"] = "2,5" },
		"wrong unit":         func(p *Product) { p.Values["Length"] = "2.5 m" },
		"choice not allowed": func(p *Product) { p.Values["Weave"] = "Jacquard" },
		"no unit of sale":    func(p *Product) { p.Unit = "" },
		"title missing":      func(p *Product) { p.Title = "" },
	}
	for name, f := range cases {
		p := readyProduct()
		p.Values = map[string]string{"Length": "250", "Weave": "plain", "Colour": "indigo"}
		f(&p)
		if Ready(Check(p, &c)) {
			t.Errorf("%s: still ready", name)
		}
	}
	// The unit typed after the number is accepted when it is the parameter's unit.
	p := readyProduct()
	p.Values["Length"] = "250 cm"
	if !Ready(Check(p, &c)) {
		t.Error("250 cm refused for a cm parameter")
	}
}

// Trap 20: "plain " and "PLAIN" are GeM's "Plain"; a near miss is named.
func TestChoiceMatchingAndLookAlikes(t *testing.T) {
	if v, ok := MatchChoice(" PLAIN ", []string{"Plain", "Twill"}); !ok || v != "Plain" {
		t.Fatalf("got %q %v", v, ok)
	}
	c := sheetCat()
	p := readyProduct()
	p.Values["Weave"] = "Twil"
	issues := Check(p, &c)
	found := false
	for _, i := range issues {
		if strings.Contains(i.Message, "did you mean Twill") {
			found = true
		}
	}
	if !found {
		t.Fatalf("no look-alike named: %+v", issues)
	}
}

func TestCategoryCleanRefusesTypedTwice(t *testing.T) {
	c := sheetCat()
	c.Params = append(c.Params, SpecParam{Name: "length ", Kind: KindText})
	if _, err := c.Clean(); err == nil {
		t.Error("Length and length accepted as two parameters")
	}
	c = sheetCat()
	c.Params[1].Choices = []string{"Plain", "plain"}
	if _, err := c.Clean(); err == nil {
		t.Error("Plain and plain accepted as two choices")
	}
	c = sheetCat()
	c.Params[0].Kind = "— choose —"
	if _, err := c.Clean(); err == nil {
		t.Error("placeholder kind accepted")
	}
	d := New()
	if _, _, err := d.PutCategory(sheetCat2("Bed Sheets"), false); err != nil {
		t.Fatal(err)
	}
	if _, _, err := d.PutCategory(sheetCat2("bedsheets"), false); err == nil {
		t.Error("bedsheets added beside Bed Sheets")
	}
}

func sheetCat2(name string) Category {
	c := sheetCat()
	c.ID = ""
	c.Name = name
	return c
}

// Trap 24: a category change names the products it leaves behind, before saving.
func TestCategoryImpactBeforeSaving(t *testing.T) {
	d := New()
	c, _, err := d.PutCategory(sheetCat2("Sheets"), false)
	if err != nil {
		t.Fatal(err)
	}
	in := ProductInput{CategoryID: c.ID, Title: "Indigo sheet", HSN: "63041910", MRP: "1,200", Offer: "1000", Unit: "piece", Stock: "40", Origin: "India", LocalContent: "100",
		Values: map[string]string{"Length": "250", "Weave": "Plain"}}
	if _, issues, err := d.PutProduct(in); err != nil || !Ready(issues) {
		t.Fatalf("%v %+v", err, issues)
	}
	changed := c
	changed.Params = []SpecParam{{Name: "Weave", Kind: KindChoice, Choices: []string{"Plain", "Twill"}, Mandatory: true},
		{Name: "Thread count", Kind: KindNumber, Mandatory: true}}
	_, impact, err := d.PutCategory(changed, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(impact) != 1 || !impact[0].WasReady || impact[0].NowReady || len(impact[0].LostValues) != 1 || impact[0].LostValues[0] != "Length" {
		t.Fatalf("impact: %+v", impact)
	}
	if got := d.FindCategory(c.ID); len(got.Params) != 3 {
		t.Fatal("dry run changed the category")
	}
	if err := d.DeleteCategory(c.ID); err == nil {
		t.Fatal("category deleted with a product under it")
	}
}

func TestListingCSVCarriesNoticeAndNotReady(t *testing.T) {
	d := New()
	c, _, _ := d.PutCategory(sheetCat2("Sheets"), false)
	if _, _, err := d.PutProduct(ProductInput{CategoryID: c.ID, Title: "=cmd|' /C calc'!A0", Values: map[string]string{"Weave": "twill"}}); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := WriteListingCSV(&buf, d); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.HasPrefix(out, `"Working sheet of the GeM Seller Kit, not GeM's upload format`) && !strings.HasPrefix(out, "Working sheet") {
		t.Errorf("no notice first: %q", out[:80])
	}
	if !strings.Contains(out, "NOT READY") || !strings.Contains(out, "'=cmd") || !strings.Contains(out, "Weave: Twill") {
		t.Errorf("csv: %s", out)
	}
}

func TestParseProductAmountsAndStock(t *testing.T) {
	if _, err := ParseProduct(ProductInput{MRP: "1,5"}); err == nil {
		t.Error("MRP 1,5 accepted")
	}
	if _, err := ParseProduct(ProductInput{Stock: "2.5"}); err == nil {
		t.Error("stock 2.5 accepted")
	}
	p, err := ParseProduct(ProductInput{MRP: "1,250.50", Stock: "1,000", LocalContent: "80"})
	if err != nil || p.MRPPaise != 1250_50 || p.Stock != 1000 || *p.LocalBP != 8000 {
		t.Errorf("%+v %v", p, err)
	}
}
