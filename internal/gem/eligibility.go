package gem

import (
	"fmt"
	"strings"
)

// Answer is a yes/no question the user may not have answered yet. An
// unanswered question is never read as either.
type Answer string

const (
	Yes     Answer = "yes"
	No      Answer = "no"
	Unknown Answer = ""
)

func parseAnswer(s, what string) (Answer, error) {
	switch Answer(strings.ToLower(strings.TrimSpace(s))) {
	case Yes:
		return Yes, nil
	case No:
		return No, nil
	case Unknown:
		return Unknown, nil
	}
	return Unknown, fmt.Errorf("%s: %q is not yes, no or blank", what, s)
}

// Entity forms the ownership tests are written for.
var entities = map[string]string{
	"proprietorship":   "Proprietorship",
	"partnership":      "Partnership firm",
	"private-company":  "Private limited company",
	"cooperative":      "Cooperative society",
	"producer-company": "Producer company",
	"llp":              "Limited liability partnership",
	"shg":              "Self-help group (not registered as a firm)",
	"other":            "Other",
}

// Profile is what the seller group says about itself.
type Profile struct {
	Name            string `json:"name"`
	Entity          string `json:"entity"`
	Udyam           Answer `json:"udyam"`
	InvestmentPaise *int64 `json:"investmentPaise"`
	TurnoverPaise   *int64 `json:"turnoverPaise"`
	ExportPaise     *int64 `json:"exportPaise"`
	MakesItself     Answer `json:"makesItself"`    // makes the goods or provides the service itself
	SCSTProprietor  Answer `json:"scstProprietor"` // proprietorship only
	SCSTShareBP     *int64 `json:"scstShareBP"`    // partnership or private company
	UdyamShowsSCST  Answer `json:"udyamShowsSCST"`
	UdyamShowsWomen Answer `json:"udyamShowsWomen"`
	WomenLed        Answer `json:"womenLed"` // women entrepreneur or women SHG, for Womaniya
	DPIIT           Answer `json:"dpiit"`
}

// ProfileInput is the profile as typed, with amounts still as text, so the
// comma rules of ParseRupees are applied in one place.
type ProfileInput struct {
	Name            string `json:"name"`
	Entity          string `json:"entity"`
	Udyam           string `json:"udyam"`
	Investment      string `json:"investment"`
	Turnover        string `json:"turnover"`
	Exports         string `json:"exports"`
	MakesItself     string `json:"makesItself"`
	SCSTProprietor  string `json:"scstProprietor"`
	SCSTShare       string `json:"scstShare"`
	UdyamShowsSCST  string `json:"udyamShowsSCST"`
	UdyamShowsWomen string `json:"udyamShowsWomen"`
	WomenLed        string `json:"womenLed"`
	DPIIT           string `json:"dpiit"`
}

func optRupees(s, what string) (*int64, error) {
	if strings.TrimSpace(s) == "" {
		return nil, nil
	}
	v, err := ParseRupees(s)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", what, err)
	}
	return &v, nil
}

// ParseProfile checks every field and refuses the whole form on the first
// bad one, saying which.
func ParseProfile(in ProfileInput) (Profile, error) {
	p := Profile{Name: strings.TrimSpace(in.Name), Entity: strings.TrimSpace(in.Entity)}
	if len(p.Name) > 200 {
		return p, fmt.Errorf("the name is too long")
	}
	if _, ok := entities[p.Entity]; p.Entity != "" && !ok {
		return p, fmt.Errorf("%q is not one of the business forms this tool knows", in.Entity)
	}
	var err error
	answers := []struct {
		dst  *Answer
		src  string
		what string
	}{
		{&p.Udyam, in.Udyam, "Udyam registration"},
		{&p.MakesItself, in.MakesItself, "makes the goods itself"},
		{&p.SCSTProprietor, in.SCSTProprietor, "SC/ST proprietor"},
		{&p.UdyamShowsSCST, in.UdyamShowsSCST, "Udyam shows SC/ST"},
		{&p.UdyamShowsWomen, in.UdyamShowsWomen, "Udyam shows women ownership"},
		{&p.WomenLed, in.WomenLed, "women-led"},
		{&p.DPIIT, in.DPIIT, "DPIIT recognition"},
	}
	for _, a := range answers {
		if *a.dst, err = parseAnswer(a.src, a.what); err != nil {
			return p, err
		}
	}
	if p.InvestmentPaise, err = optRupees(in.Investment, "investment"); err != nil {
		return p, err
	}
	if p.TurnoverPaise, err = optRupees(in.Turnover, "turnover"); err != nil {
		return p, err
	}
	if p.ExportPaise, err = optRupees(in.Exports, "export sales"); err != nil {
		return p, err
	}
	if strings.TrimSpace(in.SCSTShare) != "" {
		bp, err := ParsePercent(in.SCSTShare)
		if err != nil {
			return p, fmt.Errorf("SC/ST share: %w", err)
		}
		p.SCSTShareBP = &bp
	}
	return p, nil
}

// Buyer types as a bid document names them.
var buyerTypes = map[string]string{
	"central": "Central ministry or department",
	"cpse":    "Central public sector enterprise (CPSE)",
	"state":   "State government department or state PSU",
	"other":   "Other (autonomous body, local body, cooperative...)",
}

// Tender is what one bid says, as the user read it from the bid document.
type Tender struct {
	BuyerType        string `json:"buyerType"`
	WorksContract    Answer `json:"worksContract"`
	ItemInUdyamNIC   Answer `json:"itemInUdyamNIC"`
	JointBid         Answer `json:"jointBid"`         // joint venture or consortium bid
	BidMSEPreference Answer `json:"bidMSEPreference"` // the GeM bid document offers MSE purchase preference
	OwnPricePaise    *int64 `json:"ownPricePaise"`    // our quoted total
	L1PricePaise     *int64 `json:"l1PricePaise"`     // lowest quoted total
	L1IsMSE          Answer `json:"l1IsMSE"`          // the L1 bidder is itself an MSE
	Divisible        Answer `json:"divisible"`        // the quantity can be split between suppliers
}

// CondState is how one condition stands on the answers given.
type CondState string

const (
	Met     CondState = "met"
	Failed  CondState = "failed"
	Missing CondState = "unanswered"
)

// Cond is one condition of a preference, stated so the user can check it.
type Cond struct {
	Text  string    `json:"text"`
	State CondState `json:"state"`
	Rule  string    `json:"rule"`
}

// Standing is the overall reading of a preference on the answers given.
// There is no "eligible": the bid document and the buyer decide.
type Standing string

const (
	ConditionsMet Standing = "conditions-met" // every stated condition is met on your answers
	NotMet        Standing = "not-met"        // at least one condition fails
	Incomplete    Standing = "incomplete"     // nothing fails, but something is unanswered
	Information   Standing = "information"    // not a benefit with conditions; what the rule says
)

// Item is one row of the eligibility map.
type Item struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Gives      string   `json:"gives"`
	Standing   Standing `json:"standing"`
	Conditions []Cond   `json:"conditions"`
	Needs      []string `json:"needs"` // certificates and documents
	Outcome    string   `json:"outcome"`
	Rules      []string `json:"rules"`
	Unverified bool     `json:"unverified"` // relies on a rule this tool could not source
}

// Map is the whole eligibility map for one seller and, optionally, one bid.
type Map struct {
	Class     ClassResult `json:"class"`
	Items     []Item      `json:"items"`
	Draft     bool        `json:"draft"` // at least one item relies on an unverified rule
	ForBid    bool        `json:"forBid"`
	RulesUsed []Rule      `json:"rulesUsed"`
}

func yesCond(a Answer, text, rule string) Cond {
	switch a {
	case Yes:
		return Cond{text, Met, rule}
	case No:
		return Cond{text, Failed, rule}
	}
	return Cond{text, Missing, rule}
}

func noCond(a Answer, text, rule string) Cond {
	switch a {
	case No:
		return Cond{text, Met, rule}
	case Yes:
		return Cond{text, Failed, rule}
	}
	return Cond{text, Missing, rule}
}

func standing(conds []Cond) Standing {
	s := ConditionsMet
	for _, c := range conds {
		if c.State == Failed {
			return NotMet
		}
		if c.State == Missing {
			s = Incomplete
		}
	}
	return s
}

func rulesOf(conds []Cond, extra ...string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, id := range append(func() []string {
		ids := []string{}
		for _, c := range conds {
			ids = append(ids, c.Rule)
		}
		return ids
	}(), extra...) {
		if id != "" && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

func classCond(c ClassResult) Cond {
	text := "Micro or small on both the investment and the turnover test (medium enterprises get none of these benefits)"
	switch {
	case c.Class == NoFigure:
		return Cond{text, Missing, "class"}
	case c.Class.IsMSE():
		return Cond{text + ": " + c.Class.Label(), Met, "class"}
	}
	return Cond{text + ": " + c.Class.Label(), Failed, "medium-out"}
}

// sellerConds are the conditions about the seller that every PPP benefit shares.
func sellerConds(p Profile, c ClassResult) []Cond {
	return []Cond{
		yesCond(p.Udyam, "Registered on Udyam", "udyam"),
		classCond(c),
		yesCond(p.MakesItself, "Makes the goods (or provides the service) itself, not as a trader, distributor or sole agent", "makes-itself"),
	}
}

// tenderConds are the conditions about one bid. Without a bid they are all
// unanswered, so nothing reads as met for a tender nobody has looked at.
func tenderConds(t *Tender) []Cond {
	if t == nil {
		t = &Tender{}
	}
	buyer := Cond{"Buyer is a central ministry, department or CPSE", Missing, "central-only"}
	switch t.BuyerType {
	case "central", "cpse":
		buyer.State = Met
	case "state", "other":
		buyer.State = Failed
		buyer.Text = "Buyer is a central ministry, department or CPSE (this one is not: the central order does not bind it; the bid document says whether it gives an MSE preference under its own rules)"
	}
	return []Cond{
		buyer,
		noCond(t.WorksContract, "Not a works contract", "works-out"),
		yesCond(t.ItemInUdyamNIC, "The tendered item is covered by an NIC code on your Udyam registration", "nic-item"),
		noCond(t.JointBid, "Not a joint-venture or consortium bid", "no-jv"),
	}
}

// BuildMap works out the eligibility map. t may be nil when no bid is chosen.
func BuildMap(p Profile, t *Tender, params Params) Map {
	class := Classify(p.InvestmentPaise, p.TurnoverPaise, p.ExportPaise, params)
	m := Map{Class: class, ForBid: t != nil}
	seller := sellerConds(p, class)
	tender := tenderConds(t)

	// Udyam
	udyam := Item{ID: "udyam", Title: "Udyam registration",
		Gives:      "The registration every Public Procurement Policy benefit below depends on. It is free: register only on udyamregistration.gov.in and pay nobody for it. A Udyam Assist certificate is not the same: it counts as Udyam registration for priority-sector lending only (S.O. 1296(E), 20 March 2023), so answer yes only for a Udyam Registration Certificate.",
		Conditions: []Cond{yesCond(p.Udyam, "Registered on Udyam", "udyam")},
		Needs:      []string{"Udyam Registration Certificate"}}
	udyam.Standing = standing(udyam.Conditions)
	if p.Udyam == No {
		udyam.Outcome = "Register on Udyam first. Without it none of the benefits below can be claimed."
	}
	udyam.Rules = rulesOf(udyam.Conditions)

	// Class
	cls := Item{ID: "class", Title: "MSE class", Gives: "Which class the unit is in. Only micro and small units get the procurement benefits.",
		Conditions: []Cond{classCond(class)}, Outcome: class.Explain}
	cls.Standing = standing(cls.Conditions)
	cls.Rules = rulesOf(cls.Conditions, "class")

	// EMD exemption and free tender sets
	conds := append(append([]Cond{}, seller...), tender...)
	emd := Item{ID: "emd", Title: "No earnest money, free tender sets",
		Gives:      "Earnest money (EMD) is not charged and tender sets are free. A performance guarantee or security deposit is still due. The buyer may also relax prior turnover and prior experience; that is its choice.",
		Conditions: conds,
		Needs:      []string{"Udyam Registration Certificate showing the item's NIC code"}}
	emd.Standing = standing(conds)
	if t == nil && emd.Standing != NotMet {
		emd.Outcome = "Choose a bid to check the conditions about the buyer and the item."
	}
	emd.Rules = rulesOf(conds, "emd-sets")

	m.Items = append(m.Items, udyam, cls, emd, priceMatch(seller, tender, t, params))

	// SC/ST sub-target
	sc := Item{ID: "scst", Title: "SC/ST-owned MSE sub-target",
		Gives: fmt.Sprintf("Central buyers aim to take %s of their yearly purchases from SC/ST-owned MSEs, within the %s from all MSEs. This is a yearly target for the buyer, not a reservation in this or any one tender.",
			FormatPercent(params.SCSTSubBP), FormatPercent(params.YearlyTargetBP)),
		Needs: []string{"Udyam registration showing SC/ST status", "A caste certificate, where the bid document asks for one"}}
	sc.Conditions = append(append([]Cond{}, seller...), scstOwnership(p, params), yesCond(p.UdyamShowsSCST, "SC/ST status is shown on the Udyam registration", "scst-owned"))
	sc.Standing = standing(sc.Conditions)
	sc.Rules = rulesOf(sc.Conditions, "targets")
	sc.Unverified = hasUnverified(sc.Rules)

	// Women sub-target
	wo := Item{ID: "women", Title: "Women-owned MSE sub-target",
		Gives: fmt.Sprintf("Central buyers aim to take %s of their yearly purchases from women-owned MSEs, within the %s from all MSEs. A yearly target for the buyer, not a reservation in any one tender.",
			FormatPercent(params.WomenSubBP), FormatPercent(params.YearlyTargetBP)),
		Needs: []string{"Udyam registration showing women ownership"}}
	wo.Conditions = append(append([]Cond{}, seller...), yesCond(p.UdyamShowsWomen, "Women ownership is shown on the Udyam registration", "women-owned"))
	wo.Standing = standing(wo.Conditions)
	wo.Rules = rulesOf(wo.Conditions, "targets")
	wo.Unverified = hasUnverified(wo.Rules)

	// Womaniya
	wy := Item{ID: "womaniya", Title: "Womaniya on GeM",
		Gives:      "A GeM showcase for products made by women entrepreneurs and women self-help groups, handicrafts and handloom among them. It brings visibility, not a price preference.",
		Conditions: []Cond{yesCond(p.WomenLed, "A women entrepreneur or a women self-help group", "womaniya")},
		Needs:      []string{"GeM seller registration", "Udyam registration showing women ownership (as government material describes these sellers)"}}
	wy.Standing = standing(wy.Conditions)
	wy.Rules = rulesOf(wy.Conditions)
	wy.Unverified = hasUnverified(wy.Rules)

	// Startup Runway
	st := Item{ID: "startup", Title: "GeM Startup Runway and startup relaxations",
		Gives:      "Startup Runway is a GeM listing route for innovative products in named startup sub-sectors. Separately, DPIIT-recognised startups may be exempted from prior experience, prior turnover and earnest money. Most artisan groups are not startups; if yours is not, this row does not apply.",
		Standing:   Information,
		Conditions: []Cond{yesCond(p.DPIIT, "Recognised as a startup by DPIIT", "startup-relax")},
		Needs:      []string{"DPIIT startup recognition certificate (sources disagree on whether Startup Runway itself needs it)"}}
	if p.DPIIT == No {
		st.Outcome = "Not a DPIIT-recognised startup: the startup relaxations do not apply."
	}
	st.Rules = rulesOf(st.Conditions, "startup-runway")
	st.Unverified = true

	m.Items = append(m.Items, sc, wo, wy, st)

	seen := map[string]bool{}
	for _, it := range m.Items {
		if it.Unverified {
			m.Draft = true
		}
		for _, id := range it.Rules {
			if r, ok := RuleByID(id); ok && !seen[id] {
				seen[id] = true
				m.RulesUsed = append(m.RulesUsed, r)
			}
		}
	}
	return m
}

func hasUnverified(ids []string) bool {
	for _, id := range ids {
		if r, ok := RuleByID(id); ok && !r.Verified {
			return true
		}
	}
	return false
}

// scstOwnership applies the FAQ's test for the business form given.
func scstOwnership(p Profile, params Params) Cond {
	switch p.Entity {
	case "proprietorship":
		return yesCond(p.SCSTProprietor, "The proprietor is SC/ST", "scst-owned")
	case "partnership", "private-company":
		text := fmt.Sprintf("SC/ST partners or promoters hold at least %s", FormatPercent(params.SCSTShareBP))
		if p.SCSTShareBP == nil {
			return Cond{text, Missing, "scst-owned"}
		}
		if *p.SCSTShareBP >= params.SCSTShareBP {
			return Cond{text + fmt.Sprintf(" (you said %s)", FormatPercent(*p.SCSTShareBP)), Met, "scst-owned"}
		}
		return Cond{text + fmt.Sprintf(" (you said %s)", FormatPercent(*p.SCSTShareBP)), Failed, "scst-owned"}
	case "":
		return Cond{"SC/ST ownership test for your business form (choose the form first)", Missing, "scst-owned"}
	}
	return Cond{"SC/ST ownership: the FAQ gives no test for a " + strings.ToLower(entities[p.Entity]) + "; ask the buyer or the MSME Development and Facilitation Office", Missing, "scst-other-entity"}
}

// priceMatch is the L1 + band purchase preference for one bid.
func priceMatch(seller, tender []Cond, t *Tender, params Params) Item {
	it := Item{ID: "price-match", Title: fmt.Sprintf("Match the lowest price (L1 + %s)", FormatPercent(params.BandBP)),
		Gives: fmt.Sprintf("If the lowest bid is not from an MSE, an MSE within L1 + %s may bring its price down to L1 and supply at least %s of the tendered value, or the whole order where it cannot be split.",
			FormatPercent(params.BandBP), FormatPercent(params.MatchShareBP)),
		Needs: []string{"Udyam Registration Certificate", "Readiness to supply at the L1 price"}}
	if t == nil {
		t = &Tender{}
	}
	conds := append(append([]Cond{}, seller...), tender...)
	conds = append(conds,
		yesCond(t.BidMSEPreference, "The GeM bid document offers MSE purchase preference", "price-match"),
		noCond(t.L1IsMSE, "The lowest (L1) bidder is not itself an MSE", "price-match"))
	band, outcome := bandCond(t, params)
	conds = append(conds, band)
	it.Conditions = conds
	it.Standing = standing(conds)
	it.Outcome = outcome
	if it.Standing == ConditionsMet {
		share := fmt.Sprintf("at least %s of the tendered value", FormatPercent(params.MatchShareBP))
		switch t.Divisible {
		case No:
			share = "the whole order, as the quantity cannot be split"
		case Unknown:
			share += " (or the whole order if the quantity cannot be split: say which)"
		}
		it.Outcome = fmt.Sprintf("%s On your answers the buyer may offer you %s at the L1 price. Only the lowest MSE in the band is asked first; you are asked only if every MSE below you in the band refuses.", outcome, share)
	}
	it.Rules = rulesOf(conds)
	return it
}

// InBand reports whether own is within L1 + band, in exact integer
// arithmetic: own * 10000 <= l1 * (10000 + band). A price exactly on the
// band edge is within it.
func InBand(own, l1, bandBP int64) bool {
	return MulDivHalfUp(own, 10000, 1) <= MulDivHalfUp(l1, 10000+bandBP, 1)
}

func bandCond(t *Tender, params Params) (Cond, string) {
	text := fmt.Sprintf("Your price is within L1 + %s", FormatPercent(params.BandBP))
	if t.OwnPricePaise == nil || t.L1PricePaise == nil {
		return Cond{text + " (give both prices once the bids are opened)", Missing, "price-match"}, ""
	}
	own, l1 := *t.OwnPricePaise, *t.L1PricePaise
	if l1 <= 0 {
		return Cond{text + " (the L1 price must be more than nought)", Missing, "price-match"}, ""
	}
	limit := MulDivHalfUp(l1, 10000+params.BandBP, 10000)
	if own < l1 {
		return Cond{text + fmt.Sprintf(": your %s is below the L1 you typed (%s), so you would be L1 yourself. Check both prices.", FormatRupees(own), FormatRupees(l1)), Missing, "price-match"}, ""
	}
	gap := fmt.Sprintf("Your %s against L1 %s: the band runs to %s.", FormatRupees(own), FormatRupees(l1), FormatRupees(limit))
	if InBand(own, l1, params.BandBP) {
		return Cond{text + ": " + gap, Met, "price-match"}, gap
	}
	return Cond{text + ": " + gap, Failed, "price-match"}, gap + " You are outside the band, so the preference does not reach this bid."
}

// EntityLabel and BuyerTypeLabel give the words for a stored code.
func EntityLabel(code string) string    { return entities[code] }
func BuyerTypeLabel(code string) string { return buyerTypes[code] }

// Entities and BuyerTypes list the codes for the interface's drop-downs.
func Entities() map[string]string   { return entities }
func BuyerTypes() map[string]string { return buyerTypes }
