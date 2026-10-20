package money

import "testing"

func TestMinorUnits(t *testing.T) {
	for _, tc := range []struct {
		s string
		n int64
	}{{"1", 100}, {"0.01", 1}, {"12.30", 1230}, {"999999.99", 99999999}} {
		n, err := MinorUnits(tc.s)
		if err != nil || n != tc.n {
			t.Fatalf("%q: %d %v", tc.s, n, err)
		}
	}
	for _, s := range []string{"", "0", "0.00", "-1", "NaN", "Inf", "1e2", "1.001", " 1", "+1", ".1", "1.", "1000000", "999999999999999999999999999"} {
		if _, err := MinorUnits(s); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
}
func TestCurrency(t *testing.T) {
	for _, s := range []string{"usd", "cad", "eur", "gbp"} {
		if !SupportedCurrency(s) {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"jpy", "xxx", "USD", ""} {
		if SupportedCurrency(s) {
			t.Fatal(s)
		}
	}
}

func TestPayableRange(t *testing.T) {
	for _, n := range []int64{0, 1, 99, 100000000} {
		if Payable(n, "usd") {
			t.Fatal("unsupported charge amount")
		}
	}
	if !Payable(100, "usd") || Payable(100, "jpy") {
		t.Fatal("invalid range or currency")
	}
}
