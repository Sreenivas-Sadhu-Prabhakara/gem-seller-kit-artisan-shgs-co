package gem

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sort"
	"time"
)

// Data is everything one seller group keeps: its profile, the figures, the
// categories it copied from GeM, its products and its watchlist.
type Data struct {
	Version    int        `json:"version"`
	Profile    Profile    `json:"profile"`
	Params     Params     `json:"params"`
	Categories []Category `json:"categories"`
	Products   []Product  `json:"products"`
	Bids       []Bid      `json:"bids"`
}

// New is an empty kit with the shipped figures.
func New() *Data {
	d := &Data{Version: 1, Params: DefaultParams()}
	d.Normalise()
	return d
}

// Normalise makes nil lists empty so the interface never sees null.
func (d *Data) Normalise() {
	if d.Version == 0 {
		d.Version = 1
	}
	if d.Categories == nil {
		d.Categories = []Category{}
	}
	if d.Products == nil {
		d.Products = []Product{}
	}
	if d.Bids == nil {
		d.Bids = []Bid{}
	}
	for i := range d.Products {
		if d.Products[i].Values == nil {
			d.Products[i].Values = map[string]string{}
		}
	}
	for i := range d.Bids {
		if d.Bids[i].History == nil {
			d.Bids[i].History = []Event{}
		}
	}
}

func newID() string {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		panic(err) // crypto/rand does not fail on supported platforms
	}
	return hex.EncodeToString(b)
}

// SetProfile replaces the profile with the parsed form.
func (d *Data) SetProfile(in ProfileInput) error {
	p, err := ParseProfile(in)
	if err != nil {
		return err
	}
	d.Profile = p
	return nil
}

// SetParams replaces the figures after checking them.
func (d *Data) SetParams(p Params) error {
	if err := p.Validate(); err != nil {
		return err
	}
	d.Params = p
	return nil
}

// FindCategory returns the category with this id, or nil.
func (d *Data) FindCategory(id string) *Category {
	for i := range d.Categories {
		if d.Categories[i].ID == id {
			return &d.Categories[i]
		}
	}
	return nil
}

// PutCategory adds or replaces a category. With dryRun it changes nothing
// and only reports what the change would do to products already filed under
// it, so the user sees the leftovers before saving.
func (d *Data) PutCategory(in Category, dryRun bool) (Category, []Impact, error) {
	c, err := in.Clean()
	if err != nil {
		return c, nil, err
	}
	for _, other := range d.Categories {
		if other.ID != c.ID && Key(other.Name) == Key(c.Name) {
			return c, nil, fmt.Errorf("%q is already in your catalog as %q", c.Name, other.Name)
		}
	}
	existing := d.FindCategory(c.ID)
	if c.ID != "" && existing == nil {
		return c, nil, fmt.Errorf("that category is no longer in your catalog")
	}
	impact := []Impact{}
	if existing != nil {
		impact = CategoryImpact(*existing, c, d.Products)
	}
	if dryRun {
		return c, impact, nil
	}
	if existing != nil {
		*existing = c
	} else {
		c.ID = newID()
		d.Categories = append(d.Categories, c)
	}
	return c, impact, nil
}

// DeleteCategory removes a category no product uses.
func (d *Data) DeleteCategory(id string) error {
	n := 0
	for _, p := range d.Products {
		if p.CategoryID == id {
			n++
		}
	}
	if n > 0 {
		return fmt.Errorf("%d product(s) are filed under this category: move or delete them first", n)
	}
	for i := range d.Categories {
		if d.Categories[i].ID == id {
			d.Categories = append(d.Categories[:i], d.Categories[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("that category is not in your catalog")
}

// PutProduct adds or replaces a product. An incomplete product is saved —
// a listing is built up over days — and its issues are returned with it.
func (d *Data) PutProduct(in ProductInput) (Product, []Issue, error) {
	p, err := ParseProduct(in)
	if err != nil {
		return p, nil, err
	}
	c := d.FindCategory(p.CategoryID)
	if c == nil {
		return p, nil, fmt.Errorf("choose one of your catalog categories first")
	}
	if p.Title == "" {
		return p, nil, fmt.Errorf("give the product a title")
	}
	for _, other := range d.Products {
		if other.ID != p.ID && Key(other.Title) == Key(p.Title) && other.CategoryID == p.CategoryID {
			return p, nil, fmt.Errorf("%q is already in this category as %q", p.Title, other.Title)
		}
	}
	if p.ID == "" {
		p.ID = newID()
		d.Products = append(d.Products, p)
	} else {
		found := false
		for i := range d.Products {
			if d.Products[i].ID == p.ID {
				d.Products[i] = p
				found = true
			}
		}
		if !found {
			return p, nil, fmt.Errorf("that product is no longer in your catalog")
		}
	}
	return p, Check(p, c), nil
}

// DeleteProduct removes one product.
func (d *Data) DeleteProduct(id string) error {
	for i := range d.Products {
		if d.Products[i].ID == id {
			d.Products = append(d.Products[:i], d.Products[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("that product is not in your catalog")
}

// ProductRow is a product with its checks, for the catalog screen.
type ProductRow struct {
	Product  Product `json:"product"`
	Category string  `json:"category"`
	Issues   []Issue `json:"issues"`
	Ready    bool    `json:"ready"`
}

// ProductRows checks every product against its category as it is now.
func (d *Data) ProductRows() []ProductRow {
	rows := []ProductRow{}
	for _, p := range d.Products {
		c := d.FindCategory(p.CategoryID)
		issues := Check(p, c)
		name := ""
		if c != nil {
			name = c.Name
		}
		rows = append(rows, ProductRow{p, name, issues, Ready(issues)})
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].Category != rows[j].Category {
			return rows[i].Category < rows[j].Category
		}
		return rows[i].Product.Title < rows[j].Product.Title
	})
	return rows
}

// Check refuses a loaded kit whose bids would be read wrongly: an unknown
// status reads as "submitted" and hides a missed deadline, and two bids with
// one id would let an edit or a delete land on the wrong one.
func (d *Data) Check() error {
	seen := map[string]bool{}
	for _, b := range d.Bids {
		if !b.Status.valid() {
			return fmt.Errorf("bid %q has the unknown status %q", b.Number, b.Status)
		}
		if seen[b.ID] {
			return fmt.Errorf("two bids have the id %q", b.ID)
		}
		seen[b.ID] = true
	}
	return nil
}

// FindBid returns the bid with this id, or nil.
func (d *Data) FindBid(id string) *Bid {
	for i := range d.Bids {
		if d.Bids[i].ID == id {
			return &d.Bids[i]
		}
	}
	return nil
}

// PutBid adds or updates a bid and appends what changed to its history.
func (d *Data) PutBid(in BidInput, now time.Time) (Bid, error) {
	b, err := ParseBid(in)
	if err != nil {
		return b, err
	}
	for _, other := range d.Bids {
		if other.ID != b.ID && Key(other.Number) == Key(b.Number) {
			return b, fmt.Errorf("bid %q is already on the watchlist as %q", b.Number, other.Number)
		}
	}
	at := now.In(IST)
	if b.ID == "" {
		b.ID = newID()
		b.History = []Event{{at, fmt.Sprintf("added to the watchlist: %s, bid end %s IST", b.Status.Label(), b.Deadline.In(IST).Format("2 Jan 2006 15:04"))}}
		b.History = append(b.History, lateNote(Bid{}, b, now)...)
		d.Bids = append(d.Bids, b)
		return b, nil
	}
	old := d.FindBid(b.ID)
	if old == nil {
		return b, fmt.Errorf("that bid is no longer on the watchlist")
	}
	b.History = append([]Event{}, old.History...)
	for _, c := range Changes(*old, b) {
		b.History = append(b.History, Event{at, c})
	}
	b.History = append(b.History, lateNote(*old, b, now)...)
	*old = b
	return b, nil
}

// lateNote warns, in the history itself, when a bid is marked submitted only
// after its deadline has passed: GeM does not take bids after the bid end, so
// either it was submitted earlier and recorded late, or it was not submitted.
func lateNote(old, b Bid, now time.Time) []Event {
	if b.Status == "submitted" && old.Status != "submitted" && !now.Before(b.Deadline) {
		return []Event{{now.In(IST), "marked submitted after the bid end time: check on GeM that the bid really went in before it closed"}}
	}
	return nil
}

// DeleteBid removes a bid from the watchlist.
func (d *Data) DeleteBid(id string) error {
	for i := range d.Bids {
		if d.Bids[i].ID == id {
			d.Bids = append(d.Bids[:i], d.Bids[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("that bid is not on the watchlist")
}

// Watchlist is the board at now, with each bid linked to the catalog
// category of the same name (case, spaces and punctuation ignored).
func (d *Data) Watchlist(now time.Time) []BoardRow {
	rows := Board(d.Bids, now, d.Params)
	ready := map[string]int{}
	for _, r := range d.ProductRows() {
		if r.Ready {
			ready[r.Product.CategoryID]++
		}
	}
	for i := range rows {
		k := Key(rows[i].Bid.Category)
		for _, c := range d.Categories {
			if k != "" && Key(c.Name) == k {
				rows[i].CategoryMatch = c.Name
				rows[i].ReadyListings = ready[c.ID]
			}
		}
	}
	return rows
}
