package gem

import "fmt"

// Charge is the GeM seller transaction charge on one order.
type Charge struct {
	OrderPaise  int64  `json:"orderPaise"`
	ChargePaise int64  `json:"chargePaise"`
	NetPaise    int64  `json:"netPaise"`
	Band        string `json:"band"` // "free", "rate" or "flat"
	Explain     string `json:"explain"`
}

// GeMCharge works out the transaction charge on an order of the given value:
// nothing up to the free limit, the rate on the WHOLE order value above it,
// and a flat amount above the flat threshold. Half a paisa rounds up.
//
// The PIB release words the charge as a percentage "of the order value"; it
// does not say whether that value includes GST. The tool charges on the value
// it is given and says so.
func GeMCharge(order int64, p Params) Charge {
	c := Charge{OrderPaise: order}
	switch {
	case order <= p.ChargeFreeUpToPaise:
		c.Band = "free"
		c.Explain = fmt.Sprintf("Orders up to %s pay no GeM transaction charge.", FormatRupees(p.ChargeFreeUpToPaise))
	case order > p.ChargeFlatAbovePaise:
		c.Band = "flat"
		c.ChargePaise = p.ChargeFlatAmountPaise
		c.Explain = fmt.Sprintf("Orders above %s pay a flat %s.", FormatRupees(p.ChargeFlatAbovePaise), FormatRupees(p.ChargeFlatAmountPaise))
	default:
		c.Band = "rate"
		c.ChargePaise = MulDivHalfUp(order, p.ChargeRateBP, 10000)
		c.Explain = fmt.Sprintf("%s of the whole order value of %s (orders above %s pay on the full value, not only on the part above it).",
			FormatPercent(p.ChargeRateBP), FormatRupees(order), FormatRupees(p.ChargeFreeUpToPaise))
	}
	c.NetPaise = order - c.ChargePaise
	return c
}
