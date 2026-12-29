package gem

// Rule is one statement the eligibility map relies on, with where it comes
// from. Verified is false where this tool could not find an official source;
// the interface marks those "unverified: check current rules" beside the
// answer that uses them, and the printed map is stamped DRAFT.
type Rule struct {
	ID       string `json:"id"`
	Says     string `json:"says"`
	Source   string `json:"source"`
	URL      string `json:"url"`
	Checked  string `json:"checked"`
	Verified bool   `json:"verified"`
}

const (
	startupURL = "https://www.startupindia.gov.in/content/sih/en/public_procurement.html"
	gemExclURL = "https://gem.gov.in/gem-exclusive"
	tredsURL   = "https://www.taxaj.com/learn/msmed-amendment-act-2026-in-force-15-october/"
)

// Rules is every rule the tool uses, in one list.
func Rules() []Rule {
	return []Rule{
		{"udyam", "Benefits of the Public Procurement Policy go to MSEs registered on Udyam. Registration is free, only on udyamregistration.gov.in. A Udyam Assist certificate (for informal micro units) counts as Udyam registration for priority-sector lending only (S.O. 1296(E), 20 March 2023); this tool found nothing saying it gives these benefits.",
			"Ministry of MSME FAQ on the PPP for MSEs Order 2012, 27 January 2022, Q3, Q19, Q26; S.O. 1364(E) of 2025; S.O. 1296(E) of 20 March 2023, as quoted in the RBI circular on formalising informal micro enterprises on the Udyam Assist Platform", pppFAQ, "2026-12-29", true},
		{"class", "A unit is micro, small or medium only when it is within both the investment and the turnover limit of the class; export sales are left out of turnover.",
			"S.O. 1364(E), 21 March 2025, in force from 1 April 2025", udyamURL, "2026-12-22", true},
		{"medium-out", "Medium enterprises do not get the Public Procurement Policy benefits; the policy is for micro and small enterprises.",
			"Public Procurement Policy for MSEs Order 2012", pppNews, "2026-12-22", true},
		{"makes-itself", "The policy covers goods produced and services rendered by the MSE. Traders, distributors and sole agents are excluded even with a Udyam number (traders register on Udyam for priority-sector lending only).",
			"FAQ of 27 January 2022, Q18 and Q49 (O.M. 5/2(2)/2021-E/P&G/Policy, 2 July 2021)", pppFAQ, "2026-12-29", true},
		{"works-out", "Works contracts are outside the policy.",
			"FAQ of 27 January 2022, Q18 and Q32", pppFAQ, "2026-12-29", true},
		{"central-only", "The order binds central government ministries, departments and central public sector enterprises. It does not apply to state government buyers, who may have their own policy.",
			"FAQ of 27 January 2022, Q28 and Q34", pppFAQ, "2026-12-29", true},
		{"nic-item", "The benefit for an item goes only to an MSE registered on Udyam for that item group (NIC code).",
			"FAQ of 27 January 2022, Q29", pppFAQ, "2026-12-29", true},
		{"no-jv", "Joint ventures and consortiums cannot take the benefits, because Udyam does not register them.",
			"FAQ of 27 January 2022, Q47 and Q48", pppFAQ, "2026-12-29", true},
		{"emd-sets", "MSEs get tender sets free of cost and do not pay earnest money. A performance guarantee or security deposit is still due. Buyers may relax prior turnover and prior experience for MSEs, subject to quality and technical specifications; that is the buyer's choice.",
			"FAQ of 27 January 2022, Q11, Q20 and Q30", pppFAQ, "2026-12-29", true},
		{"price-match", "Where the lowest bid (L1) is not from an MSE, an MSE quoting within L1 + 15% may supply at least 25% of the tendered value by bringing its price down to L1, or the whole order where the item cannot be split. Only the lowest MSE in the band is asked first; the next is asked only if it refuses.",
			"FAQ of 27 January 2022, Q8 and Q21", pppFAQ, "2026-12-29", true},
		{"targets", "25% of a central buyer's yearly purchases are to come from MSEs, of which 4% from SC/ST-owned and 3% from women-owned MSEs. These are yearly targets for the buyer, not a reservation in any one tender; where such MSEs do not take part, the sub-target is met from other MSEs.",
			"FAQ of 27 January 2022, Q1, Q2 and Q31", pppFAQ, "2026-12-29", true},
		{"scst-owned", "SC/ST-owned means: a proprietorship whose proprietor is SC/ST; a partnership whose SC/ST partners hold at least 51%; a private limited company in which SC/ST promoters hold at least 51%. SC/ST and women status must be disclosed on the Udyam registration.",
			"FAQ of 27 January 2022, Q22 and Q36", pppFAQ, "2026-12-29", true},
		{"scst-other-entity", "The FAQ gives no SC/ST ownership test for a cooperative, producer company, LLP or self-help group.",
			"FAQ of 27 January 2022, Q22 (silent on these forms)", pppFAQ, "2026-12-29", false},
		{"women-owned", "What makes an MSE women-owned for the 3% sub-target (a share or control test) is not stated in the FAQ this tool read. The tool relies on the women status shown on the Udyam registration.",
			"Not found; check current rules", "", "", false},
		{"womaniya", "Womaniya on GeM showcases products made by women entrepreneurs and women self-help groups, including handicrafts and handloom. It is a showcase, not a price preference. Government material describes these sellers as Udyam-verified women MSEs.",
			"GeM 'GeM exclusive' page, viewed 29 December 2026", gemExclURL, "2026-12-29", false},
		{"startup-runway", "GeM Startup Runway lets startups list innovative products under startup sub-sectors. Sources disagree on whether DPIIT recognition is needed to list there: GeM's own page says 'irrespective of DPIIT certification', other pages say recognition is required. Handicraft and handloom are not among the sub-sectors the GeM page names.",
			"GeM 'GeM exclusive' page and Startup India public procurement page, viewed 29 December 2026", gemExclURL, "2026-12-29", false},
		{"startup-relax", "DPIIT-recognised startups may be exempted from prior experience, prior turnover and earnest money in public procurement.",
			"Startup India public procurement page (read from a search summary only)", startupURL, "2026-12-29", false},
		{"treds-cpse", "A central public sector enterprise must settle MSME invoices through TReDS: a government direction from 30 June 2026, then section 15A of the MSMED Act from 15 October 2026. Platforms: RXIL, M1xchange, Invoicemart, C2treds, DTX.",
			"Law check of 22 December 2026, confirmed by a second agent", tredsURL, "2026-12-22", true},
		{"treds-other", "This tool found no duty for this kind of buyer to settle MSME invoices through TReDS. Companies with turnover above Rs 250 crore must be registered on TReDS but may still decline an invoice.",
			"Law check of 22 December 2026, confirmed by a second agent", tredsURL, "2026-12-22", true},
		{"gem-charge", "GeM transaction charge: nothing on orders up to Rs 10 lakh, 0.30% of the order value above that, a flat Rs 3 lakh on orders above Rs 10 crore. No caution money since July 2025.",
			"PIB release of 28 October 2026", pibGeM, "2026-12-22", true},
	}
}

// RuleByID finds one rule. Every ID used in this package is in Rules; a
// test checks that.
func RuleByID(id string) (Rule, bool) {
	for _, r := range Rules() {
		if r.ID == id {
			return r, true
		}
	}
	return Rule{}, false
}
