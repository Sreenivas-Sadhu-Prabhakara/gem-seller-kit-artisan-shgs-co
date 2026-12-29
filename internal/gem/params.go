package gem

import (
	"errors"
	"fmt"
)

// Params holds every statutory figure the tool computes with, in one place,
// so the operator can correct a figure when the rule changes without waiting
// for a new release. Each default below carries its source in Sources; a value
// the operator has changed is shown as "changed by you" next to the default.
type Params struct {
	// Udyam classification limits, S.O. 1364(E) of 21 March 2025, in force
	// from 1 April 2025. A unit is in a class only when it is within BOTH
	// limits; exports are left out of turnover.
	MicroInvestPaise    int64 `json:"microInvestPaise"`
	MicroTurnoverPaise  int64 `json:"microTurnoverPaise"`
	SmallInvestPaise    int64 `json:"smallInvestPaise"`
	SmallTurnoverPaise  int64 `json:"smallTurnoverPaise"`
	MediumInvestPaise   int64 `json:"mediumInvestPaise"`
	MediumTurnoverPaise int64 `json:"mediumTurnoverPaise"`

	// GeM seller transaction charge as stated by PIB on 28 October 2026.
	ChargeFreeUpToPaise   int64 `json:"chargeFreeUpToPaise"`   // orders up to this pay nothing
	ChargeRateBP          int64 `json:"chargeRateBP"`          // of the whole order value above the free limit
	ChargeFlatAbovePaise  int64 `json:"chargeFlatAbovePaise"`  // above this the charge is flat
	ChargeFlatAmountPaise int64 `json:"chargeFlatAmountPaise"` // the flat charge

	// Public Procurement Policy for MSEs Order 2012 (as amended 2018).
	BandBP         int64 `json:"bandBP"`         // L1 + this, the price-matching band
	MatchShareBP   int64 `json:"matchShareBP"`   // at least this share of the tender for the matching MSE
	YearlyTargetBP int64 `json:"yearlyTargetBP"` // buyer's yearly target from MSEs
	SCSTSubBP      int64 `json:"scstSubBP"`      // within the yearly target, from SC/ST-owned MSEs
	WomenSubBP     int64 `json:"womenSubBP"`     // within the yearly target, from women-owned MSEs
	SCSTShareBP    int64 `json:"scstShareBP"`    // SC/ST share a partnership or private company needs

	// DueSoonHours is this tool's own convention, not a rule: a bid whose
	// deadline is this close is shown in amber.
	DueSoonHours int64 `json:"dueSoonHours"`
}

const (
	lakh  = 100_000 * 100 // in paise
	crore = 100 * lakh
)

// DefaultParams are the figures as verified for this release. Do not replace
// one with a figure from memory: change it only with a source.
func DefaultParams() Params {
	return Params{
		MicroInvestPaise:    250 * lakh, // Rs 2.5 crore
		MicroTurnoverPaise:  10 * crore,
		SmallInvestPaise:    25 * crore,
		SmallTurnoverPaise:  100 * crore,
		MediumInvestPaise:   125 * crore,
		MediumTurnoverPaise: 500 * crore,

		ChargeFreeUpToPaise:   10 * lakh,
		ChargeRateBP:          30, // 0.30%
		ChargeFlatAbovePaise:  10 * crore,
		ChargeFlatAmountPaise: 3 * lakh,

		BandBP:         1500,
		MatchShareBP:   2500,
		YearlyTargetBP: 2500,
		SCSTSubBP:      400,
		WomenSubBP:     300,
		SCSTShareBP:    5100,

		DueSoonHours: 72,
	}
}

// ParamSource says where one default came from.
type ParamSource struct {
	Field    string `json:"field"`
	Label    string `json:"label"`
	Unit     string `json:"unit"` // "paise", "bp" or "hours"
	Source   string `json:"source"`
	URL      string `json:"url"`
	Checked  string `json:"checked"`
	Verified bool   `json:"verified"`
}

const (
	udyamURL = "https://udyamregistration.gov.in/"
	pibGeM   = "https://www.pib.gov.in/PressReleasePage.aspx?PRID=2329780"
	pppFAQ   = "https://www.dcmsme.gov.in/NewFAQs01022022.pdf"
	pppNews  = "https://www.staffnews.in/2026/11/public-procurement-policy-for-mses-and-preference-to-mii-faqs.html"
)

// ParamSources lists every editable figure with its source, in the order the
// settings screen shows them.
func ParamSources() []ParamSource {
	udyam := "S.O. 1364(E), 21 March 2025, in force from 1 April 2025"
	gem := "PIB release of 28 October 2026 (GeM Samvad 2026); the release does not state the day the rates began"
	ppp := "Public Procurement Policy for MSEs Order 2012, as amended by S.O. 5670(E) of 8 November 2018"
	return []ParamSource{
		{"microInvestPaise", "Micro: investment up to", "paise", udyam, udyamURL, "2026-12-22", true},
		{"microTurnoverPaise", "Micro: turnover up to (exports left out)", "paise", udyam, udyamURL, "2026-12-22", true},
		{"smallInvestPaise", "Small: investment up to", "paise", udyam, udyamURL, "2026-12-22", true},
		{"smallTurnoverPaise", "Small: turnover up to (exports left out)", "paise", udyam, udyamURL, "2026-12-22", true},
		{"mediumInvestPaise", "Medium: investment up to", "paise", udyam, udyamURL, "2026-12-22", true},
		{"mediumTurnoverPaise", "Medium: turnover up to (exports left out)", "paise", udyam, udyamURL, "2026-12-22", true},
		{"chargeFreeUpToPaise", "GeM charge: orders free up to", "paise", gem, pibGeM, "2026-12-22", true},
		{"chargeRateBP", "GeM charge: rate on the order value", "bp", gem, pibGeM, "2026-12-22", true},
		{"chargeFlatAbovePaise", "GeM charge: flat charge for orders above", "paise", gem, pibGeM, "2026-12-29", true},
		{"chargeFlatAmountPaise", "GeM charge: the flat charge", "paise", gem, pibGeM, "2026-12-22", true},
		{"bandBP", "Price-matching band above L1", "bp", ppp + "; Ministry of MSME FAQ of 27 January 2022, Q8", pppFAQ, "2026-12-29", true},
		{"matchShareBP", "Matching MSE supplies at least", "bp", ppp + "; FAQ of 27 January 2022, Q8", pppFAQ, "2026-12-29", true},
		{"yearlyTargetBP", "Buyer's yearly target from MSEs", "bp", ppp + "; FAQ Q1", pppFAQ, "2026-12-29", true},
		{"scstSubBP", "Within it, from SC/ST-owned MSEs", "bp", ppp + "; FAQ Q2", pppFAQ, "2026-12-29", true},
		{"womenSubBP", "Within it, from women-owned MSEs", "bp", ppp + "; FAQ Q2", pppFAQ, "2026-12-29", true},
		{"scstShareBP", "SC/ST share a partnership or private company needs", "bp", "Ministry of MSME FAQ of 27 January 2022, Q22", pppFAQ, "2026-12-29", true},
		{"dueSoonHours", "Show a bid as due soon this many hours before its deadline", "hours", "This tool's own convention, not a rule", "", "", false},
	}
}

// Field returns a pointer to the named figure, so the settings form and the
// "changed by you" marker share one list of names.
func (p *Params) Field(name string) *int64 {
	switch name {
	case "microInvestPaise":
		return &p.MicroInvestPaise
	case "microTurnoverPaise":
		return &p.MicroTurnoverPaise
	case "smallInvestPaise":
		return &p.SmallInvestPaise
	case "smallTurnoverPaise":
		return &p.SmallTurnoverPaise
	case "mediumInvestPaise":
		return &p.MediumInvestPaise
	case "mediumTurnoverPaise":
		return &p.MediumTurnoverPaise
	case "chargeFreeUpToPaise":
		return &p.ChargeFreeUpToPaise
	case "chargeRateBP":
		return &p.ChargeRateBP
	case "chargeFlatAbovePaise":
		return &p.ChargeFlatAbovePaise
	case "chargeFlatAmountPaise":
		return &p.ChargeFlatAmountPaise
	case "bandBP":
		return &p.BandBP
	case "matchShareBP":
		return &p.MatchShareBP
	case "yearlyTargetBP":
		return &p.YearlyTargetBP
	case "scstSubBP":
		return &p.SCSTSubBP
	case "womenSubBP":
		return &p.WomenSubBP
	case "scstShareBP":
		return &p.SCSTShareBP
	case "dueSoonHours":
		return &p.DueSoonHours
	}
	return nil
}

// Changed lists the figures that differ from the shipped defaults.
func (p Params) Changed() []string {
	d := DefaultParams()
	out := []string{}
	for _, s := range ParamSources() {
		if *p.Field(s.Field) != *d.Field(s.Field) {
			out = append(out, s.Field)
		}
	}
	return out
}

// Validate refuses a set of figures that cannot be right, such as a micro
// limit above the small one or a rate typed as 30 per cent for 0.30.
func (p Params) Validate() error {
	for _, s := range ParamSources() {
		if *p.Field(s.Field) < 0 {
			return fmt.Errorf("%s cannot be negative", s.Label)
		}
	}
	if !(p.MicroInvestPaise < p.SmallInvestPaise && p.SmallInvestPaise < p.MediumInvestPaise) {
		return errors.New("investment limits must rise from micro to small to medium")
	}
	if !(p.MicroTurnoverPaise < p.SmallTurnoverPaise && p.SmallTurnoverPaise < p.MediumTurnoverPaise) {
		return errors.New("turnover limits must rise from micro to small to medium")
	}
	if p.MediumTurnoverPaise > MaxPaise || p.MediumInvestPaise > MaxPaise || p.ChargeFlatAbovePaise > MaxPaise {
		return errors.New("a limit is larger than this tool accepts")
	}
	if p.ChargeRateBP > 500 {
		return fmt.Errorf("a GeM charge of %s of the order value is not plausible: type 0.3 for 0.30%%", FormatPercent(p.ChargeRateBP))
	}
	if p.ChargeFlatAbovePaise < p.ChargeFreeUpToPaise {
		return errors.New("the flat-charge threshold must not be below the free limit")
	}
	if p.BandBP > 10000 || p.MatchShareBP > 10000 || p.YearlyTargetBP > 10000 || p.SCSTShareBP > 10000 {
		return errors.New("a percentage is above 100%")
	}
	if p.SCSTSubBP+p.WomenSubBP > p.YearlyTargetBP {
		return errors.New("the SC/ST and women sub-targets sit inside the yearly target and cannot add up to more than it")
	}
	if p.DueSoonHours > 24*60 {
		return errors.New("due-soon warning cannot be more than 60 days")
	}
	return nil
}
