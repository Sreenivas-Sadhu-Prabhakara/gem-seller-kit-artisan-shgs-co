package gem

import (
	"strings"
	"testing"
)

// A micro producer group that has answered everything the right way.
func goodProfile() Profile {
	return Profile{Entity: "proprietorship", Udyam: Yes, InvestmentPaise: ptr(20 * lakh), TurnoverPaise: ptr(60 * lakh),
		MakesItself: Yes, SCSTProprietor: Yes, UdyamShowsSCST: Yes, UdyamShowsWomen: Yes, WomenLed: Yes, DPIIT: No}
}

func goodTender() *Tender {
	return &Tender{BuyerType: "central", WorksContract: No, ItemInUdyamNIC: Yes, JointBid: No, BidMSEPreference: Yes,
		OwnPricePaise: ptr(1_10_000_00), L1PricePaise: ptr(1_00_000_00), L1IsMSE: No, Divisible: Yes}
}

func item(t *testing.T, m Map, id string) Item {
	t.Helper()
	for _, it := range m.Items {
		if it.ID == id {
			return it
		}
	}
	t.Fatalf("no item %q", id)
	return Item{}
}

func TestAllConditionsMetReadsAsConditionsMetNotEligible(t *testing.T) {
	m := BuildMap(goodProfile(), goodTender(), DefaultParams())
	for _, id := range []string{"udyam", "class", "emd", "price-match", "scst", "women", "womaniya"} {
		if s := item(t, m, id).Standing; s != ConditionsMet {
			t.Errorf("%s: %s", id, s)
		}
	}
	pm := item(t, m, "price-match")
	if !strings.Contains(pm.Outcome, "at least 25%") || !strings.Contains(pm.Outcome, "lowest MSE in the band is asked first") {
		t.Errorf("price-match outcome: %s", pm.Outcome)
	}
	for _, it := range m.Items {
		if strings.Contains(strings.ToLower(it.Outcome+it.Gives), "you are eligible") {
			t.Errorf("%s claims eligibility", it.ID)
		}
	}
}

// Way to mislead 1: showing a benefit to a trader, a works contract, a JV, a
// medium unit, an item outside the Udyam NIC codes or a state buyer.
func TestEachExclusionStopsTheBenefits(t *testing.T) {
	type mut func(p *Profile, t *Tender)
	cases := map[string]mut{
		"trader":         func(p *Profile, t *Tender) { p.MakesItself = No },
		"works contract": func(p *Profile, t *Tender) { t.WorksContract = Yes },
		"joint bid":      func(p *Profile, t *Tender) { t.JointBid = Yes },
		"medium":         func(p *Profile, t *Tender) { p.InvestmentPaise = ptr(30 * crore) },
		"not on Udyam":   func(p *Profile, t *Tender) { p.Udyam = No },
		"NIC not held":   func(p *Profile, t *Tender) { t.ItemInUdyamNIC = No },
		"state buyer":    func(p *Profile, t *Tender) { t.BuyerType = "state" },
	}
	for name, f := range cases {
		p, tn := goodProfile(), goodTender()
		f(&p, tn)
		m := BuildMap(p, tn, DefaultParams())
		for _, id := range []string{"emd", "price-match"} {
			if s := item(t, m, id).Standing; s != NotMet {
				t.Errorf("%s: %s reads %s", name, id, s)
			}
		}
	}
}

// Unanswered is never read as yes.
func TestUnansweredIsIncompleteNotMet(t *testing.T) {
	p := goodProfile()
	p.MakesItself = Unknown
	m := BuildMap(p, goodTender(), DefaultParams())
	if s := item(t, m, "emd").Standing; s != Incomplete {
		t.Fatalf("emd with the trader question unanswered: %s", s)
	}
	// No bid chosen: the tender conditions are all unanswered.
	m = BuildMap(goodProfile(), nil, DefaultParams())
	if s := item(t, m, "emd").Standing; s != Incomplete {
		t.Fatalf("emd without a bid: %s", s)
	}
	if s := item(t, m, "price-match").Standing; s != Incomplete {
		t.Fatalf("price match without a bid: %s", s)
	}
	if m.ForBid {
		t.Fatal("ForBid set without a bid")
	}
	// An empty profile meets nothing.
	m = BuildMap(Profile{}, nil, DefaultParams())
	for _, it := range m.Items {
		if it.Standing == ConditionsMet {
			t.Errorf("%s reads conditions-met on an empty profile", it.ID)
		}
	}
}

// Way to mislead 2: the band edge, L1 being an MSE, and "up to" for "at least".
func TestPriceMatchBand(t *testing.T) {
	p := DefaultParams()
	cases := []struct {
		own, l1 int64
		want    Standing
	}{
		{1_15_000_00, 1_00_000_00, ConditionsMet}, // exactly L1 + 15%
		{1_15_000_01, 1_00_000_00, NotMet},        // one paisa over
		{1_00_000_00, 1_00_000_00, ConditionsMet}, // tied with L1
		{99_999_99, 1_00_000_00, Incomplete},      // below L1: you would be L1, check the prices
		{3, 2, NotMet},                            // 3 > 2 * 1.15 = 2.3
		{23, 20, ConditionsMet},                   // 23 = 20 * 1.15 exactly, in paise
	}
	for _, c := range cases {
		tn := goodTender()
		tn.OwnPricePaise, tn.L1PricePaise = ptr(c.own), ptr(c.l1)
		if s := item(t, BuildMap(goodProfile(), tn, p), "price-match").Standing; s != c.want {
			t.Errorf("own %d, L1 %d: %s, want %s", c.own, c.l1, s, c.want)
		}
	}
	tn := goodTender()
	tn.L1IsMSE = Yes
	if s := item(t, BuildMap(goodProfile(), tn, p), "price-match").Standing; s != NotMet {
		t.Errorf("L1 is an MSE: %s", s)
	}
	tn = goodTender()
	tn.Divisible = No
	if o := item(t, BuildMap(goodProfile(), tn, p), "price-match").Outcome; !strings.Contains(o, "whole order") {
		t.Errorf("indivisible outcome: %s", o)
	}
	if g := item(t, BuildMap(goodProfile(), goodTender(), p), "price-match").Gives; strings.Contains(g, "up to 25%") || !strings.Contains(g, "at least 25%") {
		t.Errorf("gives: %s", g)
	}
	tn = goodTender()
	tn.BidMSEPreference = No
	if s := item(t, BuildMap(goodProfile(), tn, p), "price-match").Standing; s != NotMet {
		t.Errorf("bid offers no MSE preference: %s", s)
	}
}

// The 25/4/3 are yearly buyer targets, never a reservation in a tender.
func TestSubTargetsAreYearlyTargets(t *testing.T) {
	m := BuildMap(goodProfile(), goodTender(), DefaultParams())
	for _, id := range []string{"scst", "women"} {
		g := item(t, m, id).Gives
		if !strings.Contains(g, "yearly") || !strings.Contains(g, "not a reservation") {
			t.Errorf("%s: %s", id, g)
		}
	}
}

func TestSCSTOwnershipByEntity(t *testing.T) {
	p := DefaultParams()
	cases := []struct {
		entity string
		share  *int64
		prop   Answer
		want   CondState
	}{
		{"proprietorship", nil, Yes, Met},
		{"proprietorship", nil, No, Failed},
		{"partnership", ptr(5100), Unknown, Met},
		{"partnership", ptr(5099), Unknown, Failed},
		{"private-company", nil, Unknown, Missing},
		{"cooperative", ptr(10000), Unknown, Missing}, // FAQ has no test: never read as met
		{"shg", nil, Yes, Missing},
	}
	for _, c := range cases {
		got := scstOwnership(Profile{Entity: c.entity, SCSTShareBP: c.share, SCSTProprietor: c.prop}, p)
		if got.State != c.want {
			t.Errorf("%s: %s, want %s (%s)", c.entity, got.State, c.want, got.Text)
		}
	}
}

// Unsourced rules mark their rows and make the map a draft.
func TestUnverifiedRulesMarkTheMapDraft(t *testing.T) {
	m := BuildMap(goodProfile(), goodTender(), DefaultParams())
	if !m.Draft {
		t.Fatal("map not marked draft though it uses unverified rules")
	}
	if !item(t, m, "women").Unverified || !item(t, m, "startup").Unverified {
		t.Fatal("women or startup row not marked unverified")
	}
	if item(t, m, "emd").Unverified {
		t.Fatal("emd row marked unverified though its rules are sourced")
	}
}

func TestEveryRuleIDUsedExists(t *testing.T) {
	m := BuildMap(goodProfile(), goodTender(), DefaultParams())
	for _, it := range m.Items {
		for _, id := range it.Rules {
			if _, ok := RuleByID(id); !ok {
				t.Errorf("%s uses unknown rule %q", it.ID, id)
			}
		}
		for _, c := range it.Conditions {
			if _, ok := RuleByID(c.Rule); !ok {
				t.Errorf("%s condition %q uses unknown rule %q", it.ID, c.Text, c.Rule)
			}
		}
	}
	for _, r := range Rules() {
		if r.Verified && r.URL == "" {
			t.Errorf("rule %s is verified but has no source URL", r.ID)
		}
	}
	for _, id := range []string{"treds-cpse", "treds-other"} {
		if _, ok := RuleByID(id); !ok {
			t.Errorf("missing %s", id)
		}
	}
}

func TestParseProfileRefusesBadInput(t *testing.T) {
	if _, err := ParseProfile(ProfileInput{Investment: "1,5"}); err == nil {
		t.Error("1,5 accepted as an investment")
	}
	if _, err := ParseProfile(ProfileInput{Udyam: "maybe"}); err == nil {
		t.Error("maybe accepted as an answer")
	}
	if _, err := ParseProfile(ProfileInput{Entity: "— choose —"}); err == nil {
		t.Error("a placeholder label accepted as a business form")
	}
	p, err := ParseProfile(ProfileInput{Investment: "20,00,000", Turnover: "6,000,000", Udyam: "yes", SCSTShare: "51"})
	if err != nil || *p.InvestmentPaise != 20*lakh || *p.TurnoverPaise != 60*lakh || *p.SCSTShareBP != 5100 || p.Udyam != Yes {
		t.Errorf("parse: %+v %v", p, err)
	}
}

func TestParamsValidate(t *testing.T) {
	if err := DefaultParams().Validate(); err != nil {
		t.Fatal(err)
	}
	p := DefaultParams()
	p.ChargeRateBP = 3000 // 30% typed for 0.30%
	if p.Validate() == nil {
		t.Error("30% GeM charge accepted")
	}
	p = DefaultParams()
	p.MicroInvestPaise = p.SmallInvestPaise
	if p.Validate() == nil {
		t.Error("micro limit equal to small accepted")
	}
	p = DefaultParams()
	p.WomenSubBP = 2200
	if p.Validate() == nil {
		t.Error("sub-targets above the yearly target accepted")
	}
	p = DefaultParams()
	p.BandBP = 2000
	if c := p.Changed(); len(c) != 1 || c[0] != "bandBP" {
		t.Errorf("changed: %v", c)
	}
	for _, s := range ParamSources() {
		if (&p).Field(s.Field) == nil {
			t.Errorf("no field %s", s.Field)
		}
	}
}

// A Udyam Assist certificate counts as Udyam registration for priority-sector
// lending only (S.O. 1296(E), 20 March 2023). Offering it as the route to the
// procurement benefits would let an informal SHG answer "registered" and see
// the EMD and price-match rows met on a certificate that gives neither.
func TestUdyamAssistIsNotOfferedAsTheRouteToTheBenefits(t *testing.T) {
	u := item(t, BuildMap(goodProfile(), goodTender(), DefaultParams()), "udyam")
	r, _ := RuleByID("udyam")
	for _, text := range []string{u.Gives, r.Says} {
		if strings.Contains(text, "can use the Udyam Assist Platform") {
			t.Errorf("Udyam Assist is offered as a route to the benefits: %q", text)
		}
		if !strings.Contains(text, "priority-sector lending only") || !strings.Contains(text, "S.O. 1296(E)") {
			t.Errorf("the limit of a Udyam Assist certificate is not stated with its source: %q", text)
		}
	}
}
