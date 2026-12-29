package gem

import "fmt"

// Class is the Udyam class a unit falls in.
type Class string

const (
	Micro    Class = "micro"
	Small    Class = "small"
	Medium   Class = "medium"
	NotMSME  Class = "not-msme"
	NoFigure Class = "" // investment or turnover not given
)

// ClassResult shows both tests, so the user sees which one moved the unit up.
type ClassResult struct {
	Class          Class  `json:"class"`
	ByInvestment   Class  `json:"byInvestment"`
	ByTurnover     Class  `json:"byTurnover"`
	CountedPaise   int64  `json:"countedTurnoverPaise"` // turnover with exports left out
	Explain        string `json:"explain"`
	ExportsTooHigh bool   `json:"exportsTooHigh"`
}

var classRank = map[Class]int{Micro: 0, Small: 1, Medium: 2, NotMSME: 3}

func classOf(v, micro, small, medium int64) Class {
	switch {
	case v <= micro:
		return Micro
	case v <= small:
		return Small
	case v <= medium:
		return Medium
	}
	return NotMSME
}

// Classify applies the composite test: a unit is in a class only when it is
// within both the investment and the turnover limit, so the higher of the two
// answers wins. Export sales are left out of turnover. Any figure missing
// gives NoFigure, never a guess.
func Classify(investment, turnover, exports *int64, p Params) ClassResult {
	if investment == nil || turnover == nil {
		return ClassResult{Explain: "Give the investment in plant and machinery (or equipment) and the turnover to work out the class."}
	}
	var exp int64
	if exports != nil {
		exp = *exports
	}
	r := ClassResult{}
	if exp > *turnover {
		r.ExportsTooHigh = true
		r.Explain = fmt.Sprintf("Export sales (%s) are more than the whole turnover (%s). Check both figures.", FormatRupees(exp), FormatRupees(*turnover))
		return r
	}
	r.CountedPaise = *turnover - exp
	r.ByInvestment = classOf(*investment, p.MicroInvestPaise, p.SmallInvestPaise, p.MediumInvestPaise)
	r.ByTurnover = classOf(r.CountedPaise, p.MicroTurnoverPaise, p.SmallTurnoverPaise, p.MediumTurnoverPaise)
	r.Class = r.ByInvestment
	if classRank[r.ByTurnover] > classRank[r.Class] {
		r.Class = r.ByTurnover
	}
	r.Explain = fmt.Sprintf("Investment %s puts the unit in %s; turnover %s (exports of %s left out) puts it in %s. The higher of the two decides: %s.",
		FormatRupees(*investment), r.ByInvestment.Label(), FormatRupees(r.CountedPaise), FormatRupees(exp), r.ByTurnover.Label(), r.Class.Label())
	return r
}

// Label is the class in words.
func (c Class) Label() string {
	switch c {
	case Micro:
		return "micro"
	case Small:
		return "small"
	case Medium:
		return "medium"
	case NotMSME:
		return "above the medium limits (not an MSME)"
	}
	return "not worked out"
}

// IsMSE is true for micro and small only: medium enterprises get none of the
// Public Procurement Policy benefits.
func (c Class) IsMSE() bool { return c == Micro || c == Small }
