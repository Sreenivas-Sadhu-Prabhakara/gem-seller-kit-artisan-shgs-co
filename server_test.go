package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/sreenivas-sadhu-prabhakara/gem-seller-kit-artisan-shgs-co/internal/gem"
)

var clock = time.Date(2026, 12, 29, 12, 0, 0, 0, gem.IST)

func newTestServer(t *testing.T) (*Server, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "kit.json")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	ui := fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<!DOCTYPE html><title>t</title>")}}
	return NewServer(store, ui, func() time.Time { return clock }), path
}

func do(t *testing.T, srv *Server, method, target string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, target, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decoding %s: %v", rec.Body.String(), err)
	}
	return out
}

func TestEmptyStateHasListsNotNull(t *testing.T) {
	srv, _ := newTestServer(t)
	rec := do(t, srv, http.MethodGet, "/api/state", nil)
	if rec.Code != 200 {
		t.Fatalf("state %d", rec.Code)
	}
	body := rec.Body.String()
	for _, k := range []string{`"categories":[]`, `"products":[]`, `"watchlist":[]`} {
		if !strings.Contains(body, k) {
			t.Errorf("state lacks %s", k)
		}
	}
	if do(t, srv, http.MethodGet, "/", nil).Code != 200 {
		t.Error("interface not served")
	}
}

func TestCrossOriginWriteRefused(t *testing.T) {
	srv, _ := newTestServer(t)
	req := httptest.NewRequest(http.MethodPut, "/api/profile", strings.NewReader(`{"name":"x"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://evil.example")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cross-origin write answered %d", rec.Code)
	}
	req = httptest.NewRequest(http.MethodPut, "/api/profile", strings.NewReader(`{"name":"x"}`))
	req.Header.Set("Content-Type", "text/plain")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("text/plain write answered %d", rec.Code)
	}
}

func TestProfileAndEligibilityForABid(t *testing.T) {
	srv, path := newTestServer(t)
	if rec := do(t, srv, http.MethodPut, "/api/profile", gem.ProfileInput{Investment: "1,5"}); rec.Code != 400 {
		t.Fatalf("1,5 accepted: %d", rec.Code)
	}
	if _, err := os.Stat(path); err == nil {
		t.Fatal("a refused profile still wrote the data file")
	}
	rec := do(t, srv, http.MethodPut, "/api/profile", gem.ProfileInput{Entity: "proprietorship", Udyam: "yes", Investment: "20,00,000", Turnover: "60,00,000", MakesItself: "yes"})
	if rec.Code != 200 {
		t.Fatalf("profile: %s", rec.Body)
	}
	rec = do(t, srv, http.MethodPut, "/api/bid", gem.BidInput{Number: "GEM/2026/B/7000001", Deadline: "2027-01-10T15:00", BuyerType: "central",
		WorksContract: "no", ItemInUdyamNIC: "yes", JointBid: "no", BidMSEPreference: "yes", OwnPrice: "1,15,000", L1Price: "1,00,000", L1IsMSE: "no", Divisible: "yes"})
	if rec.Code != 200 {
		t.Fatalf("bid: %s", rec.Body)
	}
	bid := decode[gem.Bid](t, rec)
	m := decode[gem.Map](t, do(t, srv, http.MethodGet, "/api/eligibility?bid="+bid.ID, nil))
	for _, it := range m.Items {
		if it.ID == "price-match" && it.Standing != gem.ConditionsMet {
			t.Fatalf("price match at exactly L1+15%%: %s", it.Standing)
		}
	}
	if rec := do(t, srv, http.MethodGet, "/api/eligibility?bid=nope", nil); rec.Code != 404 {
		t.Fatalf("unknown bid: %d", rec.Code)
	}
	general := decode[gem.Map](t, do(t, srv, http.MethodGet, "/api/eligibility", nil))
	if general.ForBid {
		t.Fatal("no bid given but map says for a bid")
	}
	// The saved file survives a restart.
	store, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	store.Read(func(d *gem.Data) {
		if len(d.Bids) != 1 || d.Profile.Udyam != gem.Yes {
			t.Fatalf("after reopening: %+v", d)
		}
	})
}

func TestCategoryDryRunSavesNothing(t *testing.T) {
	srv, _ := newTestServer(t)
	cat := gem.Category{Name: "Made-up sheets", Craft: "handloom", Source: "test", Params: []gem.SpecParam{{Name: "Length", Kind: gem.KindNumber, Unit: "cm", Mandatory: true}}}
	rec := do(t, srv, http.MethodPut, "/api/category", cat)
	saved := decode[categoryResponse](t, rec)
	if !saved.Saved || saved.Category.ID == "" {
		t.Fatalf("category: %s", rec.Body)
	}
	do(t, srv, http.MethodPut, "/api/product", gem.ProductInput{CategoryID: saved.Category.ID, Title: "Sheet", Values: map[string]string{"Length": "250"}})
	changed := saved.Category
	changed.Params = []gem.SpecParam{{Name: "Width", Kind: gem.KindNumber, Unit: "cm", Mandatory: true}}
	dry := decode[categoryResponse](t, do(t, srv, http.MethodPut, "/api/category?dryRun=1", changed))
	if dry.Saved || len(dry.Impact) != 1 || len(dry.Impact[0].LostValues) != 1 {
		t.Fatalf("dry run: %+v", dry)
	}
	st := decode[stateResponse](t, do(t, srv, http.MethodGet, "/api/state", nil))
	if st.Categories[0].Params[0].Name != "Length" {
		t.Fatal("dry run changed the category")
	}
	if rec := do(t, srv, http.MethodDelete, "/api/category?id="+saved.Category.ID, nil); rec.Code != 404 {
		t.Fatalf("deleting a used category: %d", rec.Code)
	}
	csv := do(t, srv, http.MethodGet, "/api/listing.csv", nil).Body.String()
	if !strings.Contains(csv, "not GeM's upload format") || !strings.Contains(csv, "NOT READY") {
		t.Fatalf("csv: %s", csv)
	}
}

func TestChargeAndParams(t *testing.T) {
	srv, _ := newTestServer(t)
	c := decode[gem.Charge](t, do(t, srv, http.MethodGet, "/api/charge?value=25,00,000", nil))
	if c.ChargePaise != 7500_00 {
		t.Fatalf("charge: %+v", c)
	}
	if rec := do(t, srv, http.MethodGet, "/api/charge?value=25,00,00", nil); rec.Code != 400 {
		t.Fatal("misplaced group accepted")
	}
	if rec := do(t, srv, http.MethodPut, "/api/params", map[string]string{"chargeRateBP": "30"}); rec.Code != 400 {
		t.Fatal("a 30% GeM charge accepted")
	}
	rec := do(t, srv, http.MethodPut, "/api/params", map[string]string{"chargeRateBP": "0.25", "dueSoonHours": "48"})
	if rec.Code != 200 {
		t.Fatalf("params: %s", rec.Body)
	}
	st := decode[stateResponse](t, rec)
	for _, p := range st.Params {
		if p.Field == "chargeRateBP" && (!p.Changed || p.Value != 25) {
			t.Fatalf("rate row: %+v", p)
		}
		if p.Field == "dueSoonHours" && p.Value != 48 {
			t.Fatalf("hours row: %+v", p)
		}
	}
	do(t, srv, http.MethodPost, "/api/params/reset", nil)
	c = decode[gem.Charge](t, do(t, srv, http.MethodGet, "/api/charge?value=25,00,000", nil))
	if c.ChargePaise != 7500_00 {
		t.Fatal("reset did not restore the rate")
	}
}

func TestUnknownFieldAndPlaceholderRefused(t *testing.T) {
	srv, _ := newTestServer(t)
	if rec := do(t, srv, http.MethodPut, "/api/profile", map[string]string{"udyamNumber": "UDYAM-XX-00-0000000"}); rec.Code != 400 {
		t.Fatal("an unknown field was accepted")
	}
	if rec := do(t, srv, http.MethodPut, "/api/bid", gem.BidInput{Number: "B", Deadline: "2027-01-10T15:00", BuyerType: "— choose —"}); rec.Code != 400 {
		t.Fatal("a placeholder buyer type was accepted")
	}
}
