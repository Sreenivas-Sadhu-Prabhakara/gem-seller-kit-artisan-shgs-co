package gem

import (
	"strings"
	"testing"
	"time"
)

func at(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02T15:04", s, IST)
	if err != nil {
		panic(err)
	}
	return t
}

// Way to mislead 4: a deadline read in the wrong time zone, and a deadline
// that passed with no bid reading as anything other than missed.
func TestDeadlineInIST(t *testing.T) {
	d, err := ParseDeadline("2026-12-30T23:30")
	if err != nil {
		t.Fatal(err)
	}
	if got := d.UTC().Format("2006-01-02 15:04"); got != "2026-12-30 18:00" {
		t.Fatalf("23:30 IST is %s UTC", got)
	}
	if _, err := ParseDeadline("2026-12-30"); err == nil || !strings.Contains(err.Error(), "no time") {
		t.Fatalf("a date with no time accepted: %v", err)
	}
	b := Bid{Deadline: d, Status: "preparing"}
	p := DefaultParams()
	// 23:29 IST, given as a UTC instant, is still before the deadline.
	if r := Row(b, time.Date(2026, 12, 30, 17, 59, 0, 0, time.UTC), p); r.Urgency != DueSoon {
		t.Fatalf("a minute before: %s", r.Urgency)
	}
	if r := Row(b, time.Date(2026, 12, 30, 18, 0, 0, 0, time.UTC), p); r.Urgency != Missed {
		t.Fatalf("at the deadline: %s", r.Urgency)
	}
	b.Status = "watching"
	if r := Row(b, at("2027-01-05T10:00"), p); r.Urgency != Missed || !strings.Contains(r.Left, "ago") {
		t.Fatalf("days after: %s %s", r.Urgency, r.Left)
	}
	b.Status = "submitted"
	if r := Row(b, at("2027-01-05T10:00"), p); r.Urgency != Submitted {
		t.Fatalf("submitted: %s", r.Urgency)
	}
	b.Status = "lost"
	if r := Row(b, at("2027-01-05T10:00"), p); r.Urgency != ClosedBid {
		t.Fatalf("lost: %s", r.Urgency)
	}
	b.Status = "preparing"
	if r := Row(b, at("2026-12-20T10:00"), p); r.Urgency != Open {
		t.Fatalf("ten days ahead: %s", r.Urgency)
	}
}

func TestBoardOrderMissedFirst(t *testing.T) {
	now := at("2026-12-29T12:00")
	bids := []Bid{
		{Number: "late-open", Deadline: at("2027-01-20T15:00"), Status: "watching"},
		{Number: "soon", Deadline: at("2026-12-30T15:00"), Status: "preparing"},
		{Number: "won", Deadline: at("2026-11-01T15:00"), Status: "won"},
		{Number: "missed", Deadline: at("2026-12-28T15:00"), Status: "preparing"},
	}
	rows := Board(bids, now, DefaultParams())
	order := []string{}
	for _, r := range rows {
		order = append(order, r.Bid.Number)
	}
	if strings.Join(order, ",") != "missed,soon,late-open,won" {
		t.Fatalf("order %v", order)
	}
	c := Summarise(rows)
	if c.Missed != 1 || c.DueSoon != 1 || c.Open != 1 || c.Closed != 1 {
		t.Fatalf("counts %+v", c)
	}
}

func TestPutBidHistoryAndDuplicates(t *testing.T) {
	d := New()
	now := at("2026-12-29T12:00")
	in := BidInput{Number: "GEM/2026/B/1234567", Title: "Bed sheets", Deadline: "2027-01-10T15:00", Status: "watching", Value: "12,00,000"}
	b, err := d.PutBid(in, now)
	if err != nil {
		t.Fatal(err)
	}
	dup := in
	dup.Number = " gem 2026 b 1234567 "
	if _, err := d.PutBid(dup, now); err == nil {
		t.Fatal("the same bid typed another way was added twice")
	}
	// A corrigendum moves the deadline; then it is marked submitted late.
	upd := in
	upd.ID = b.ID
	upd.Deadline = "2027-01-15T15:00"
	if _, err := d.PutBid(upd, now); err != nil {
		t.Fatal(err)
	}
	upd.Status = "submitted"
	got, err := d.PutBid(upd, at("2027-01-16T09:00"))
	if err != nil {
		t.Fatal(err)
	}
	h := []string{}
	for _, e := range got.History {
		h = append(h, e.What)
	}
	all := strings.Join(h, " | ")
	for _, want := range []string{"added to the watchlist", "bid end moved from 10 Jan 2027 15:00 to 15 Jan 2027 15:00", "status changed from Watching to Bid submitted", "after the bid end time"} {
		if !strings.Contains(all, want) {
			t.Errorf("history lacks %q: %s", want, all)
		}
	}
	if len(got.History) != 4 {
		t.Errorf("history has %d lines: %s", len(got.History), all)
	}
	if _, err := d.PutBid(BidInput{Number: "x", Deadline: "2027-01-10T15:00", Status: "— choose —"}, now); err == nil {
		t.Error("a placeholder status accepted")
	}
}

func TestWatchlistLinksCategoryTypedDifferently(t *testing.T) {
	d := New()
	c, _, _ := d.PutCategory(sheetCat2("Handloom Cotton Bed Sheets"), false)
	_, _, _ = d.PutProduct(ProductInput{CategoryID: c.ID, Title: "Indigo sheet", HSN: "63041910", MRP: "1200", Offer: "1000", Unit: "piece", Stock: "40", Origin: "India", LocalContent: "100",
		Values: map[string]string{"Length": "250", "Weave": "Plain"}})
	now := at("2026-12-29T12:00")
	if _, err := d.PutBid(BidInput{Number: "B1", Category: "handloom cotton bedsheets", Deadline: "2027-01-10T15:00", BuyerType: "cpse", Value: "25,00,000"}, now); err != nil {
		t.Fatal(err)
	}
	r := d.Watchlist(now)[0]
	if r.CategoryMatch != "Handloom Cotton Bed Sheets" || r.ReadyListings != 1 {
		t.Fatalf("match %q, ready %d", r.CategoryMatch, r.ReadyListings)
	}
	if r.Charge == nil || r.Charge.ChargePaise != 7500_00 {
		t.Fatalf("charge %+v", r.Charge)
	}
	if !strings.Contains(r.TReDS, "must settle") {
		t.Fatalf("CPSE TReDS line: %q", r.TReDS)
	}
}

// A saved record put back through its form comes out the same.
func TestFormsRoundTrip(t *testing.T) {
	d := New()
	b, err := d.PutBid(BidInput{Number: "B9", Deadline: "2027-01-10T15:00", Value: "12,34,567.89", OwnPrice: "1,15,000", L1Price: "100000", L1IsMSE: "no", BuyerType: "central"}, at("2026-12-29T10:00"))
	if err != nil {
		t.Fatal(err)
	}
	again, err := ParseBid(b.Input())
	if err != nil || *again.ValuePaise != *b.ValuePaise || !again.Deadline.Equal(b.Deadline) || *again.Tender.OwnPricePaise != 1_15_000_00 || again.Tender.L1IsMSE != No {
		t.Fatalf("%+v %v", again, err)
	}
	p, _ := ParseProfile(ProfileInput{Investment: "20,00,000.50", SCSTShare: "51.5", Udyam: "yes"})
	p2, err := ParseProfile(p.Input())
	if err != nil || *p2.InvestmentPaise != *p.InvestmentPaise || *p2.SCSTShareBP != 5150 {
		t.Fatalf("%+v %v", p2, err)
	}
}
