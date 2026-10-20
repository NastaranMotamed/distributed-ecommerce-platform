package money

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

var format = regexp.MustCompile(`^[0-9]+(\.[0-9]{1,2})?$`)

// MinorUnits accepts positive decimal amounts up to Stripe's eight-digit limit.
func MinorUnits(amount string) (int64, error) {
	if len(amount) > 12 || !format.MatchString(amount) {
		return 0, errors.New("invalid amount")
	}
	parts := strings.SplitN(amount, ".", 2)
	fraction := "00"
	if len(parts) == 2 {
		fraction = (parts[1] + "0")[:2]
	}
	n, err := strconv.ParseInt(parts[0]+fraction, 10, 64)
	if err != nil || n <= 0 || n > 99999999 {
		return 0, errors.New("unsupported amount")
	}
	return n, nil
}
func SupportedCurrency(s string) bool { return s == "usd" || s == "cad" || s == "eur" || s == "gbp" }

// The application deliberately supports a minimum of one major currency unit.
func Payable(n int64, currency string) bool {
	return SupportedCurrency(currency) && n >= 100 && n <= 99999999
}
