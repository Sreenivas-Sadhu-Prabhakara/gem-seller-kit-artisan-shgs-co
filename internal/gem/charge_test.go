package gem

import "testing"

func TestGeMChargeBands(t *testing.T) {
	p := DefaultParams()
	cases := []struct {
		order, want int64
		band        string
	}{
		{0, 0, "free"},
		{10 * lakh, 0, "free"},           // exactly Rs 10 lakh pays nothing
		{10*lakh + 100, 3000_00, "rate"}, // Rs 10,00,001: 0.30% of the WHOLE value, Rs 3,000.003 -> Rs 3,000.00 (a cliff at Rs 10 lakh)
		{25 * lakh, 7500_00, "rate"},     // Rs 25 lakh -> Rs 7,500
		{10 * crore, 3 * lakh, "rate"},   // Rs 10 crore -> Rs 3 lakh by the rate
		{10*crore + 1, 3 * lakh, "flat"}, // above Rs 10 crore -> flat Rs 3 lakh
		{50 * crore, 3 * lakh, "flat"},   // flat, not 0.30%
		{12_34_567_00, 3703_70, "rate"},  // Rs 12,34,567 * 0.003 = 3,703.701 -> 3,703.70
		{1_000_016_67, 3000_05, "rate"},  // Rs 10,00,016.67 -> 3,000.05001 -> 3,000.05
	}
	for _, c := range cases {
		got := GeMCharge(c.order, p)
		if got.ChargePaise != c.want || got.Band != c.band || got.NetPaise != c.order-c.want {
			t.Errorf("GeMCharge(%s) = %s (%s), want %s (%s)", FormatRupees(c.order), FormatRupees(got.ChargePaise), got.Band, FormatRupees(c.want), c.band)
		}
	}
}

func TestGeMChargeRoundsHalfPaisaUp(t *testing.T) {
	p := DefaultParams()
	// 0.30% of 10,00,050.00 rupees = 3,000.15; of 10,00,001.50 = 3,000.0045 -> 3,000.00;
	// of 10,00,005.00 = 3,000.015 -> 3,000.02 (half up).
	if got := GeMCharge(10_00_005_00, p).ChargePaise; got != 3000_02 {
		t.Fatalf("half paisa: got %s", FormatRupees(got))
	}
}
