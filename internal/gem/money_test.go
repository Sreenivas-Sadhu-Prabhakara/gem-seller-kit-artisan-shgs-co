package gem

import "testing"

// Trap 25: a comma is a thousands separator only when well formed.
func TestParseRupeesCommas(t *testing.T) {
	good := map[string]int64{
		"1,00,000":     1_00_000_00,
		"100,000":      1_00_000_00,
		"12,34,56,789": 12_34_56_789_00,
		"1,234,567.5":  1_234_567_50,
		"Rs 2,500.75":  2_500_75,
		"₹999":         999_00,
		"":             0,
	}
	for in, want := range good {
		got, err := ParseRupees(in)
		if err != nil || got != want {
			t.Errorf("ParseRupees(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"1,5", "1,00,00", "80,50", "1.234", "12,3456", "-500", "abc", "1,00,000.123"} {
		if got, err := ParseRupees(in); err == nil {
			t.Errorf("ParseRupees(%q) = %d, want a refusal", in, got)
		}
	}
}

func TestFormatRupeesIndianGrouping(t *testing.T) {
	cases := map[int64]string{0: "Rs 0.00", 5: "Rs 0.05", 1_00_000_00: "Rs 1,00,000.00", 12_34_56_789_01: "Rs 12,34,56,789.01"}
	for in, want := range cases {
		if got := FormatRupees(in); got != want {
			t.Errorf("FormatRupees(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestParsePercent(t *testing.T) {
	cases := map[string]int64{"0.3": 30, "0.30%": 30, "51": 5100, "15": 1500, "100": 10000}
	for in, want := range cases {
		if got, err := ParsePercent(in); err != nil || got != want {
			t.Errorf("ParsePercent(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"101", "0.305", "x", "5,1"} {
		if _, err := ParsePercent(in); err == nil {
			t.Errorf("ParsePercent(%q) accepted", in)
		}
	}
}
