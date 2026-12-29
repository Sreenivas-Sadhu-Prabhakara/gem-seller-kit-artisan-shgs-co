package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/sreenivas-sadhu-prabhakara/gem-seller-kit-artisan-shgs-co/internal/gem"
)

// maxBodyBytes caps every request body; the interface never sends anything large.
const maxBodyBytes = 1 << 20

// Server wires the local web interface and the JSON API over one Store.
// Everything is same-origin and nothing is fetched from anywhere else.
type Server struct {
	store *Store
	ui    fs.FS
	now   func() time.Time // taken fresh on every request
	mux   *http.ServeMux
}

// NewServer builds the router. now is the clock; tests pass a fixed one.
func NewServer(store *Store, ui fs.FS, now func() time.Time) *Server {
	s := &Server{store: store, ui: ui, now: now, mux: http.NewServeMux()}
	s.mux.Handle("GET /", http.FileServerFS(ui))
	s.mux.HandleFunc("GET /api/state", s.handleState)
	s.mux.HandleFunc("GET /api/eligibility", s.handleEligibility)
	s.mux.HandleFunc("GET /api/charge", s.handleCharge)
	s.mux.HandleFunc("GET /api/listing.csv", s.handleListingCSV)
	s.mux.HandleFunc("PUT /api/profile", s.handleProfile)
	s.mux.HandleFunc("PUT /api/params", s.handleParams)
	s.mux.HandleFunc("POST /api/params/reset", s.handleParamsReset)
	s.mux.HandleFunc("PUT /api/category", s.handleCategory)
	s.mux.HandleFunc("DELETE /api/category", s.handleDelete(func(d *gem.Data, id string) error { return d.DeleteCategory(id) }))
	s.mux.HandleFunc("PUT /api/product", s.handleProduct)
	s.mux.HandleFunc("DELETE /api/product", s.handleDelete(func(d *gem.Data, id string) error { return d.DeleteProduct(id) }))
	s.mux.HandleFunc("PUT /api/bid", s.handleBid)
	s.mux.HandleFunc("DELETE /api/bid", s.handleDelete(func(d *gem.Data, id string) error { return d.DeleteBid(id) }))
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Frame-Options", "DENY")
	// A page on another site could otherwise post to this loopback API from
	// the user's browser. Writes must come from this page's own origin.
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		if origin := r.Header.Get("Origin"); origin != "" && origin != "http://"+r.Host {
			writeError(w, http.StatusForbidden, fmt.Errorf("a request from %s was refused: only this tool's own page may change its data", origin))
			return
		}
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") && r.ContentLength != 0 {
			writeError(w, http.StatusUnsupportedMediaType, fmt.Errorf("send JSON"))
			return
		}
	}
	s.mux.ServeHTTP(w, r)
}

type option struct {
	Code  string `json:"code"`
	Label string `json:"label"`
}

func options(m map[string]string) []option {
	out := []option{}
	for k, v := range m {
		out = append(out, option{k, v})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out
}

type paramRow struct {
	gem.ParamSource
	Value       int64  `json:"value"`
	Default     int64  `json:"default"`
	Changed     bool   `json:"changed"`
	Text        string `json:"text"`        // as the settings field takes it
	DefaultShow string `json:"defaultShow"` // the shipped figure, for reading
}

type productRow struct {
	gem.ProductRow
	Form  gem.ProductInput `json:"form"`
	Specs []string         `json:"specs"`
}

type boardRow struct {
	gem.BoardRow
	Form gem.BidInput `json:"form"`
}

type stateResponse struct {
	Now           string           `json:"now"`
	DataFile      string           `json:"dataFile"`
	Profile       gem.ProfileInput `json:"profile"`
	Params        []paramRow       `json:"params"`
	Rules         []gem.Rule       `json:"rules"`
	Entities      []option         `json:"entities"`
	BuyerTypes    []option         `json:"buyerTypes"`
	Statuses      []option         `json:"statuses"`
	Categories    []gem.Category   `json:"categories"`
	Products      []productRow     `json:"products"`
	Watchlist     []boardRow       `json:"watchlist"`
	Counts        gem.Counts       `json:"counts"`
	ListingNotice string           `json:"listingNotice"`
}

func (s *Server) state() stateResponse {
	now := s.now()
	out := stateResponse{Now: now.In(gem.IST).Format("Mon 2 Jan 2006, 15:04") + " IST", DataFile: s.store.Path(),
		Rules: gem.Rules(), Entities: options(gem.Entities()), BuyerTypes: options(gem.BuyerTypes()), ListingNotice: gem.ListingNotice}
	for _, st := range gem.Statuses() {
		out.Statuses = append(out.Statuses, option{string(st.Code), st.Label})
	}
	s.store.Read(func(d *gem.Data) {
		out.Profile = d.Profile.Input()
		def := gem.DefaultParams()
		cur := d.Params
		for _, src := range gem.ParamSources() {
			v, dv := *cur.Field(src.Field), *def.Field(src.Field)
			out.Params = append(out.Params, paramRow{src, v, dv, v != dv, gem.ParamText(src.Unit, v), gem.ParamDisplay(src.Unit, dv)})
		}
		out.Categories = append([]gem.Category{}, d.Categories...)
		out.Products = []productRow{}
		for _, r := range d.ProductRows() {
			out.Products = append(out.Products, productRow{r, r.Product.Input(), gem.Specs(r.Product, d.FindCategory(r.Product.CategoryID))})
		}
		rows := d.Watchlist(now)
		out.Counts = gem.Summarise(rows)
		out.Watchlist = []boardRow{}
		for _, r := range rows {
			out.Watchlist = append(out.Watchlist, boardRow{r, r.Bid.Input()})
		}
	})
	return out
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.state())
}

func (s *Server) handleEligibility(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("bid"))
	var out gem.Map
	found := true
	s.store.Read(func(d *gem.Data) {
		if id == "" {
			out = gem.BuildMap(d.Profile, nil, d.Params)
			return
		}
		b := d.FindBid(id)
		if b == nil {
			found = false
			return
		}
		t := b.Tender
		out = gem.BuildMap(d.Profile, &t, d.Params)
	})
	if !found {
		writeError(w, http.StatusNotFound, fmt.Errorf("that bid is not on the watchlist"))
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCharge(w http.ResponseWriter, r *http.Request) {
	v, err := gem.ParseRupees(r.URL.Query().Get("value"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if v <= 0 {
		writeError(w, http.StatusBadRequest, fmt.Errorf("give the order value in rupees"))
		return
	}
	var p gem.Params
	s.store.Read(func(d *gem.Data) { p = d.Params })
	writeJSON(w, http.StatusOK, gem.GeMCharge(v, p))
}

func (s *Server) handleListingCSV(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="gem-listing-working-sheet.csv"`)
	s.store.Read(func(d *gem.Data) { _ = gem.WriteListingCSV(w, d) })
}

// write decodes the body into in, runs fn as one saved change, and answers
// with fn's result or the fresh state.
func write[T any](s *Server, w http.ResponseWriter, r *http.Request, fn func(d *gem.Data, in T) (any, error)) {
	var in T
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var result any
	if err := s.store.Write(func(d *gem.Data) error {
		var err error
		result, err = fn(d, in)
		return err
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if result == nil {
		result = s.state()
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleProfile(w http.ResponseWriter, r *http.Request) {
	write(s, w, r, func(d *gem.Data, in gem.ProfileInput) (any, error) { return nil, d.SetProfile(in) })
}

// paramsInput carries each figure as typed: rupees for amounts, a percentage
// for rates, whole hours for the due-soon warning.
type paramsInput map[string]string

func (s *Server) handleParams(w http.ResponseWriter, r *http.Request) {
	write(s, w, r, func(d *gem.Data, in paramsInput) (any, error) {
		next := d.Params
		for _, src := range gem.ParamSources() {
			typed, ok := in[src.Field]
			if !ok {
				continue
			}
			var v int64
			var err error
			switch src.Unit {
			case "paise":
				v, err = gem.ParseRupees(typed)
			case "bp":
				v, err = gem.ParsePercent(typed)
			default:
				v, err = gem.ParseRupees(typed)
				if err == nil && v%100 != 0 {
					err = fmt.Errorf("%q: give whole hours", typed)
				}
				v /= 100
			}
			if err != nil {
				return nil, fmt.Errorf("%s: %w", src.Label, err)
			}
			if strings.TrimSpace(typed) == "" {
				return nil, fmt.Errorf("%s: give a figure (use the reset button for the shipped one)", src.Label)
			}
			*next.Field(src.Field) = v
		}
		return nil, d.SetParams(next)
	})
}

func (s *Server) handleParamsReset(w http.ResponseWriter, r *http.Request) {
	if err := s.store.Write(func(d *gem.Data) error { return d.SetParams(gem.DefaultParams()) }); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, s.state())
}

type categoryResponse struct {
	Category gem.Category `json:"category"`
	Impact   []gem.Impact `json:"impact"`
	Saved    bool         `json:"saved"`
}

func (s *Server) handleCategory(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("dryRun") == "1" {
		// A dry run only reads: PutCategory changes nothing when asked not to.
		var in gem.Category
		if err := decodeBody(r, &in); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		var out categoryResponse
		var err error
		s.store.Read(func(d *gem.Data) { out.Category, out.Impact, err = d.PutCategory(in, true) })
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
		return
	}
	write(s, w, r, func(d *gem.Data, in gem.Category) (any, error) {
		c, impact, err := d.PutCategory(in, false)
		return categoryResponse{c, impact, true}, err
	})
}

type productResponse struct {
	Product gem.Product `json:"product"`
	Issues  []gem.Issue `json:"issues"`
	Ready   bool        `json:"ready"`
}

func (s *Server) handleProduct(w http.ResponseWriter, r *http.Request) {
	write(s, w, r, func(d *gem.Data, in gem.ProductInput) (any, error) {
		p, issues, err := d.PutProduct(in)
		return productResponse{p, issues, gem.Ready(issues)}, err
	})
}

func (s *Server) handleBid(w http.ResponseWriter, r *http.Request) {
	now := s.now()
	write(s, w, r, func(d *gem.Data, in gem.BidInput) (any, error) {
		b, err := d.PutBid(in, now)
		return b, err
	})
}

func (s *Server) handleDelete(fn func(d *gem.Data, id string) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimSpace(r.URL.Query().Get("id"))
		if err := s.store.Write(func(d *gem.Data) error { return fn(d, id) }); err != nil {
			writeError(w, http.StatusNotFound, err)
			return
		}
		writeJSON(w, http.StatusOK, s.state())
	}
}

func decodeBody(r *http.Request, target any) error {
	decoder := json.NewDecoder(io.LimitReader(r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("could not read the request: %w", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(true)
	_ = encoder.Encode(payload)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
