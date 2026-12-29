package gem

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

// The listing sheet below is THIS TOOL'S OWN working layout. It is not GeM's
// upload format and no field order here comes from GeM: copy each value into
// the GeM screen, and check the screen's own fields, which can change. This
// file is the only place the layout is defined.

// ListingNotice heads every listing sheet, on screen, in print and in CSV.
const ListingNotice = "Working sheet of the GeM Seller Kit, not GeM's upload format. Copy each value into the GeM screen and check it against the fields GeM shows today."

// ListingColumns is the column order of the CSV.
var ListingColumns = []string{"Category (as on GeM)", "Product title", "Ready", "HSN", "MRP (Rs)", "Offer price (Rs)", "Unit of sale", "Stock", "Country of origin", "Local content (%)", "Specifications", "Still to fix"}

func rupeesPlain(paise int64) string {
	if paise == 0 {
		return ""
	}
	return fmt.Sprintf("%d.%02d", paise/100, paise%100)
}

// Specs lists a product's specification values in the category's order,
// with choice values spelt as GeM spells them.
func Specs(p Product, c *Category) []string {
	out := []string{}
	if c == nil {
		return out
	}
	for _, sp := range c.Params {
		v, ok := p.Values[sp.Name]
		if !ok {
			continue
		}
		if sp.Kind == KindChoice {
			if canon, ok := MatchChoice(v, sp.Choices); ok {
				v = canon
			}
		}
		if sp.Kind == KindNumber && sp.Unit != "" && !strings.HasSuffix(strings.ToLower(v), strings.ToLower(sp.Unit)) {
			v += " " + sp.Unit
		}
		out = append(out, sp.Name+": "+v)
	}
	return out
}

// safe stops a spreadsheet from reading a typed value as a formula.
func safe(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

// WriteListingCSV writes every product, ready or not, with what is still to fix.
func WriteListingCSV(w io.Writer, d *Data) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{ListingNotice}); err != nil {
		return err
	}
	if err := cw.Write(ListingColumns); err != nil {
		return err
	}
	for _, r := range d.ProductRows() {
		p := r.Product
		ready := "NOT READY"
		if r.Ready {
			ready = "ready"
		}
		local := ""
		if p.LocalBP != nil {
			local = strings.TrimSuffix(FormatPercent(*p.LocalBP), "%")
		}
		stock := ""
		if p.Stock > 0 {
			stock = fmt.Sprint(p.Stock)
		}
		fix := []string{}
		for _, i := range r.Issues {
			fix = append(fix, i.Message)
		}
		row := []string{r.Category, p.Title, ready, p.HSN, rupeesPlain(p.MRPPaise), rupeesPlain(p.OfferPaise), p.Unit, stock, p.Origin, local,
			strings.Join(Specs(p, d.FindCategory(p.CategoryID)), "; "), strings.Join(fix, "; ")}
		for i := range row {
			row[i] = safe(row[i])
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}
