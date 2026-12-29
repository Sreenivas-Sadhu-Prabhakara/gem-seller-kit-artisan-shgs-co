package gem

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// This tool ships NO GeM category and NO specification list. GeM's
// categories and their parameters change and could not be sourced for this
// release; a wrong parameter list that looks official would be worse than an
// empty one. The seller copies each category exactly as GeM shows it, and the
// engine below checks every product against what was copied.

// ParamKind is how a specification parameter is answered.
type ParamKind string

const (
	KindText   ParamKind = "text"
	KindNumber ParamKind = "number"
	KindChoice ParamKind = "choice"
)

// SpecParam is one specification parameter of a GeM category.
type SpecParam struct {
	Name      string    `json:"name"`
	Kind      ParamKind `json:"kind"`
	Unit      string    `json:"unit"`    // for numbers, e.g. "cm" or "g/m2"
	Choices   []string  `json:"choices"` // for choices, as GeM lists them
	Mandatory bool      `json:"mandatory"`
}

// Category is a GeM category as the seller copied it.
type Category struct {
	ID     string      `json:"id"`
	Name   string      `json:"name"`   // exactly as GeM names it
	Craft  string      `json:"craft"`  // "handloom", "handicraft" or "other"
	Source string      `json:"source"` // where and when it was copied from
	Params []SpecParam `json:"params"`
}

// Key folds case, spaces and punctuation, so "Bed Sheets" and "bedsheets"
// are one name and "GEM/2026/B/123" and "gem 2026 b 123" are one bid.
func Key(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

var crafts = map[string]bool{"handloom": true, "handicraft": true, "other": true}

// Clean checks and tidies a category before it is saved.
func (c Category) Clean() (Category, error) {
	c.Name = strings.TrimSpace(c.Name)
	c.Source = strings.TrimSpace(c.Source)
	c.Craft = strings.TrimSpace(c.Craft)
	if c.Name == "" || Key(c.Name) == "" {
		return c, fmt.Errorf("give the category name exactly as GeM shows it")
	}
	if len(c.Name) > 300 || len(c.Source) > 500 {
		return c, fmt.Errorf("the name or source is too long")
	}
	if !crafts[c.Craft] {
		return c, fmt.Errorf("choose handloom, handicraft or other")
	}
	if len(c.Params) > 200 {
		return c, fmt.Errorf("a category of more than 200 parameters is not plausible")
	}
	seen := map[string]string{}
	out := make([]SpecParam, 0, len(c.Params))
	for i, p := range c.Params {
		p.Name = strings.TrimSpace(p.Name)
		p.Unit = strings.TrimSpace(p.Unit)
		if p.Name == "" {
			return c, fmt.Errorf("parameter %d has no name", i+1)
		}
		if prev, ok := seen[Key(p.Name)]; ok {
			return c, fmt.Errorf("parameters %q and %q are the same name typed two ways", prev, p.Name)
		}
		seen[Key(p.Name)] = p.Name
		switch p.Kind {
		case KindText, KindNumber:
			p.Choices = nil
		case KindChoice:
			choices := []string{}
			ck := map[string]string{}
			for _, ch := range p.Choices {
				ch = strings.TrimSpace(ch)
				if ch == "" {
					continue
				}
				if prev, ok := ck[Key(ch)]; ok {
					return c, fmt.Errorf("%s: choices %q and %q are the same value typed two ways", p.Name, prev, ch)
				}
				ck[Key(ch)] = ch
				choices = append(choices, ch)
			}
			if len(choices) < 2 {
				return c, fmt.Errorf("%s: a choice parameter needs at least two allowed values", p.Name)
			}
			p.Choices = choices
			p.Unit = ""
		default:
			return c, fmt.Errorf("%s: kind %q is not text, number or choice", p.Name, p.Kind)
		}
		out = append(out, p)
	}
	c.Params = out
	return c, nil
}

// Product is one listing the group is preparing for GeM. The common fields
// below are THIS TOOL'S OWN working list of what a listing needs, not GeM's
// published form; check them against the GeM screen when you upload.
type Product struct {
	ID         string            `json:"id"`
	CategoryID string            `json:"categoryId"`
	Title      string            `json:"title"`
	HSN        string            `json:"hsn"`
	MRPPaise   int64             `json:"mrpPaise"`
	OfferPaise int64             `json:"offerPaise"`
	Unit       string            `json:"unit"` // unit of sale, e.g. "piece" or "pair"
	Stock      int64             `json:"stock"`
	Origin     string            `json:"origin"`
	LocalBP    *int64            `json:"localContentBP"` // local content, basis points
	Values     map[string]string `json:"values"`         // parameter name -> value as typed
}

// ProductInput is a product as typed.
type ProductInput struct {
	ID           string            `json:"id"`
	CategoryID   string            `json:"categoryId"`
	Title        string            `json:"title"`
	HSN          string            `json:"hsn"`
	MRP          string            `json:"mrp"`
	Offer        string            `json:"offer"`
	Unit         string            `json:"unit"`
	Stock        string            `json:"stock"`
	Origin       string            `json:"origin"`
	LocalContent string            `json:"localContent"`
	Values       map[string]string `json:"values"`
}

var (
	digitsOnly = regexp.MustCompile(`^[0-9]+$`)
	decimalNum = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)
)

// ParseProduct reads the typed fields. Amounts follow ParseRupees; blanks
// are kept as blanks so the checks below can name them.
func ParseProduct(in ProductInput) (Product, error) {
	p := Product{ID: in.ID, CategoryID: strings.TrimSpace(in.CategoryID), Title: strings.TrimSpace(in.Title),
		HSN: strings.ReplaceAll(strings.TrimSpace(in.HSN), " ", ""), Unit: strings.TrimSpace(in.Unit),
		Origin: strings.TrimSpace(in.Origin), Values: map[string]string{}}
	var err error
	if p.MRPPaise, err = ParseRupees(in.MRP); err != nil {
		return p, fmt.Errorf("MRP: %w", err)
	}
	if p.OfferPaise, err = ParseRupees(in.Offer); err != nil {
		return p, fmt.Errorf("offer price: %w", err)
	}
	if s := strings.TrimSpace(in.Stock); s != "" {
		if strings.Contains(s, ".") || strings.HasPrefix(s, "-") {
			return p, fmt.Errorf("stock: %q is not a whole number of units", in.Stock)
		}
		n, err := wholePart(s, in.Stock)
		if err != nil {
			return p, fmt.Errorf("stock: %w", err)
		}
		if n > 100_000_000 {
			return p, fmt.Errorf("stock: %q is larger than this tool accepts", in.Stock)
		}
		p.Stock = n
	}
	if strings.TrimSpace(in.LocalContent) != "" {
		bp, err := ParsePercent(in.LocalContent)
		if err != nil {
			return p, fmt.Errorf("local content: %w", err)
		}
		p.LocalBP = &bp
	}
	for k, v := range in.Values {
		if len(v) > 500 {
			return p, fmt.Errorf("%s: the value is too long", k)
		}
		if v = strings.TrimSpace(v); v != "" {
			p.Values[k] = v
		}
	}
	if len(p.Title) > 300 {
		return p, fmt.Errorf("the title is too long")
	}
	return p, nil
}

// Issue is one thing standing between a product and a complete listing.
type Issue struct {
	Field   string `json:"field"`
	Blocks  bool   `json:"blocks"` // true: the listing is not ready
	Message string `json:"message"`
}

// Check compares a product with its category as currently copied. A product
// is ready only when nothing blocks; a category with no parameters loaded
// can never make a product ready, because there is nothing to check against.
func Check(p Product, c *Category) []Issue {
	issues := []Issue{}
	add := func(field string, blocks bool, format string, a ...any) {
		issues = append(issues, Issue{field, blocks, fmt.Sprintf(format, a...)})
	}
	if c == nil {
		add("category", true, "the category this product was filed under is no longer in your catalog")
		return issues
	}
	if p.Title == "" {
		add("title", true, "no product title")
	}
	switch {
	case p.HSN == "":
		add("hsn", true, "no HSN code")
	case !digitsOnly.MatchString(p.HSN) || (len(p.HSN) != 4 && len(p.HSN) != 6 && len(p.HSN) != 8):
		add("hsn", true, "HSN %q is not 4, 6 or 8 digits", p.HSN)
	}
	if p.MRPPaise <= 0 {
		add("mrp", true, "no MRP")
	}
	if p.OfferPaise <= 0 {
		add("offer", true, "no offer price")
	} else if p.MRPPaise > 0 && p.OfferPaise > p.MRPPaise {
		add("offer", true, "the offer price %s is above the MRP %s", FormatRupees(p.OfferPaise), FormatRupees(p.MRPPaise))
	}
	if p.Unit == "" {
		add("unit", true, "no unit of sale (piece, pair, set, metre...)")
	}
	if p.Stock <= 0 {
		add("stock", false, "no stock entered: a listing with nothing in stock cannot take an order")
	}
	if p.Origin == "" {
		add("origin", true, "no country of origin")
	}
	if p.LocalBP == nil {
		add("localContent", true, "no local content percentage")
	}
	if strings.TrimSpace(c.Source) == "" {
		add("category", false, "the category does not say where or when it was copied from GeM; you cannot tell later whether it is out of date")
	}
	if len(c.Params) == 0 {
		add("category", true, "the category %q has no specification parameters loaded: open it on GeM and copy its parameters in, then check this product again", c.Name)
	}
	known := map[string]bool{}
	for _, sp := range c.Params {
		known[sp.Name] = true
		v, ok := p.Values[sp.Name]
		if !ok || v == "" {
			if sp.Mandatory {
				add(sp.Name, true, "%s is mandatory and has no value", sp.Name)
			}
			continue
		}
		switch sp.Kind {
		case KindNumber:
			if msg := checkNumber(v, sp.Unit); msg != "" {
				add(sp.Name, true, "%s: %s", sp.Name, msg)
			}
		case KindChoice:
			if _, ok := MatchChoice(v, sp.Choices); !ok {
				msg := fmt.Sprintf("%s: %q is not one of the values GeM allows (%s)", sp.Name, v, strings.Join(sp.Choices, ", "))
				if near := lookAlikes(v, sp.Choices); len(near) > 0 {
					msg += "; did you mean " + strings.Join(near, " or ") + "?"
				}
				add(sp.Name, true, "%s", msg)
			}
		}
	}
	orphans := []string{}
	for name := range p.Values {
		if !known[name] {
			orphans = append(orphans, name)
		}
	}
	sort.Strings(orphans)
	for _, name := range orphans {
		add(name, false, "%s has a value (%q) but the category no longer has this parameter; it will not appear on the listing sheet", name, p.Values[name])
	}
	return issues
}

// Ready is true when no issue blocks.
func Ready(issues []Issue) bool {
	for _, i := range issues {
		if i.Blocks {
			return false
		}
	}
	return true
}

// checkNumber accepts "180" or "2.25", optionally followed by the
// parameter's own unit. A comma is refused rather than guessed at: "1,5"
// might be one and a half or fifteen.
func checkNumber(v, unit string) string {
	s := strings.TrimSpace(v)
	if unit != "" {
		ls, lu := strings.ToLower(s), strings.ToLower(unit)
		if strings.HasSuffix(ls, lu) {
			s = strings.TrimSpace(ls[:len(ls)-len(lu)])
		}
	}
	if strings.Contains(s, ",") {
		return fmt.Sprintf("%q has a comma; type the number with a full stop for decimals and no grouping (1.5, 1500)", v)
	}
	if !decimalNum.MatchString(s) {
		if unit != "" {
			return fmt.Sprintf("%q is not a number in %s", v, unit)
		}
		return fmt.Sprintf("%q is not a number", v)
	}
	return ""
}

// MatchChoice finds the allowed value the typed one means, ignoring case,
// spaces and punctuation. It returns the value as GeM spells it.
func MatchChoice(v string, choices []string) (string, bool) {
	k := Key(v)
	for _, ch := range choices {
		if Key(ch) == k {
			return ch, true
		}
	}
	return "", false
}

// lookAlikes names allowed values that share a prefix with what was typed.
func lookAlikes(v string, choices []string) []string {
	k := Key(v)
	out := []string{}
	if len(k) < 3 {
		return out
	}
	for _, ch := range choices {
		ck := Key(ch)
		if strings.HasPrefix(ck, k[:3]) || strings.Contains(ck, k) || strings.Contains(k, ck) {
			out = append(out, ch)
		}
	}
	return out
}

// Impact is what a category change would do to products already filed under
// it, reported BEFORE the change is saved.
type Impact struct {
	Product     string   `json:"product"`
	WasReady    bool     `json:"wasReady"`
	NowReady    bool     `json:"nowReady"`
	NewProblems []string `json:"newProblems"`
	LostValues  []string `json:"lostValues"`
}

// CategoryImpact compares every product under the old and new category.
func CategoryImpact(old, updated Category, products []Product) []Impact {
	out := []Impact{}
	for _, p := range products {
		if p.CategoryID != old.ID {
			continue
		}
		before, after := Check(p, &old), Check(p, &updated)
		had := map[string]bool{}
		for _, i := range before {
			had[i.Message] = true
		}
		im := Impact{Product: p.Title, WasReady: Ready(before), NowReady: Ready(after), NewProblems: []string{}, LostValues: []string{}}
		for _, i := range after {
			if !had[i.Message] {
				if strings.Contains(i.Message, "no longer has this parameter") {
					im.LostValues = append(im.LostValues, i.Field)
				} else {
					im.NewProblems = append(im.NewProblems, i.Message)
				}
			}
		}
		if len(im.NewProblems) > 0 || len(im.LostValues) > 0 || im.WasReady != im.NowReady {
			out = append(out, im)
		}
	}
	return out
}
