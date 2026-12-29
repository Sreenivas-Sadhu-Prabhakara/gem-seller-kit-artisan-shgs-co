package gem

import (
	"fmt"
	"strings"
)

// The interface edits a saved record by filling its form with the record as
// text. These turn a record back into the text the parsers accept, so the
// browser never does money arithmetic of its own.

func optText(v *int64) string {
	if v == nil {
		return ""
	}
	return fmt.Sprintf("%d.%02d", *v/100, *v%100)
}

func pctText(v *int64) string {
	if v == nil {
		return ""
	}
	return strings.TrimSuffix(FormatPercent(*v), "%")
}

// Input is the profile as its form shows it.
func (p Profile) Input() ProfileInput {
	return ProfileInput{Name: p.Name, Entity: p.Entity, Udyam: string(p.Udyam),
		Investment: optText(p.InvestmentPaise), Turnover: optText(p.TurnoverPaise), Exports: optText(p.ExportPaise),
		MakesItself: string(p.MakesItself), SCSTProprietor: string(p.SCSTProprietor), SCSTShare: pctText(p.SCSTShareBP),
		UdyamShowsSCST: string(p.UdyamShowsSCST), UdyamShowsWomen: string(p.UdyamShowsWomen), WomenLed: string(p.WomenLed), DPIIT: string(p.DPIIT)}
}

// Input is the bid as its form shows it.
func (b Bid) Input() BidInput {
	t := b.Tender
	return BidInput{ID: b.ID, Number: b.Number, Title: b.Title, Buyer: b.Buyer, Category: b.Category, Quantity: b.Quantity,
		Value: optText(b.ValuePaise), Deadline: b.Deadline.In(IST).Format("2006-01-02T15:04"), Status: string(b.Status), Notes: b.Notes,
		BuyerType: t.BuyerType, WorksContract: string(t.WorksContract), ItemInUdyamNIC: string(t.ItemInUdyamNIC), JointBid: string(t.JointBid),
		BidMSEPreference: string(t.BidMSEPreference), OwnPrice: optText(t.OwnPricePaise), L1Price: optText(t.L1PricePaise),
		L1IsMSE: string(t.L1IsMSE), Divisible: string(t.Divisible)}
}

// Input is the product as its form shows it.
func (p Product) Input() ProductInput {
	stock := ""
	if p.Stock > 0 {
		stock = fmt.Sprint(p.Stock)
	}
	values := map[string]string{}
	for k, v := range p.Values {
		values[k] = v
	}
	return ProductInput{ID: p.ID, CategoryID: p.CategoryID, Title: p.Title, HSN: p.HSN, MRP: rupeesPlain(p.MRPPaise), Offer: rupeesPlain(p.OfferPaise),
		Unit: p.Unit, Stock: stock, Origin: p.Origin, LocalContent: pctText(p.LocalBP), Values: values}
}

// ParamText shows one figure the way its settings field takes it: rupees,
// a percentage or whole hours.
func ParamText(unit string, v int64) string {
	switch unit {
	case "paise":
		return optText(&v)
	case "bp":
		return pctText(&v)
	}
	return fmt.Sprint(v)
}

// ParamDisplay shows one figure for reading: "Rs 2,50,00,000.00", "0.3%", "72 hours".
func ParamDisplay(unit string, v int64) string {
	switch unit {
	case "paise":
		return FormatRupees(v)
	case "bp":
		return FormatPercent(v)
	}
	return fmt.Sprintf("%d hours", v)
}
