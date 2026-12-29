package gem

import "testing"

func ptr(v int64) *int64 { return &v }

func TestClassifyBothTestsAndExports(t *testing.T) {
	p := DefaultParams()
	cases := []struct {
		name                string
		inv, turn, exp      int64
		want, byInv, byTurn Class
	}{
		{"micro on both, at the limits exactly", 250 * lakh, 10 * crore, 0, Micro, Micro, Micro},
		{"one paisa over the micro investment limit", 250*lakh + 1, 10 * crore, 0, Small, Small, Micro},
		{"turnover moves it up though investment is micro", 50 * lakh, 11 * crore, 0, Small, Micro, Small},
		{"exports left out bring it back to micro", 50 * lakh, 15 * crore, 6 * crore, Micro, Micro, Micro},
		{"medium gets no PPP benefit", 30 * crore, 50 * crore, 0, Medium, Medium, Small},
		{"above medium", 10 * lakh, 501 * crore, 0, NotMSME, Micro, NotMSME},
		// The 2020 limit for micro was Rs 1 crore investment / Rs 5 crore turnover; a
		// unit at Rs 2 crore / Rs 8 crore is micro under the 2025 limits.
		{"2025 limits, not 2020", 2 * crore, 8 * crore, 0, Micro, Micro, Micro},
	}
	for _, c := range cases {
		r := Classify(ptr(c.inv), ptr(c.turn), ptr(c.exp), p)
		if r.Class != c.want || r.ByInvestment != c.byInv || r.ByTurnover != c.byTurn {
			t.Errorf("%s: got %s (inv %s, turn %s), want %s (%s, %s)", c.name, r.Class, r.ByInvestment, r.ByTurnover, c.want, c.byInv, c.byTurn)
		}
	}
}

func TestClassifyMissingFiguresIsNotAGuess(t *testing.T) {
	p := DefaultParams()
	if r := Classify(nil, ptr(1), nil, p); r.Class != NoFigure || r.Class.IsMSE() {
		t.Fatalf("missing investment gave %q", r.Class)
	}
	if r := Classify(ptr(1), ptr(5*lakh), ptr(6*lakh), p); r.Class != NoFigure || !r.ExportsTooHigh {
		t.Fatalf("exports above turnover gave %q", r.Class)
	}
}
