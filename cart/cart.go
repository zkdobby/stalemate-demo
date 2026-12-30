// Package cart works out what a shopper pays.
package cart

import (
	"errors"
	"strings"
)

// Item is one line in the cart. Price is in cents.
type Item struct {
	Name     string
	Price    int
	Quantity int
}

// ErrUnknownCode is returned for a discount code the shop does not offer.
var ErrUnknownCode = errors.New("unknown discount code")

// percentOff maps each discount code to the percentage it takes off.
var percentOff = map[string]int{
	"SAVE10": 10,
	"SAVE20": 20,
}

// ShippingCents is what delivery costs unless a code makes it free.
const ShippingCents = 499

// Subtotal adds up every line in the cart.
func Subtotal(items []Item) int {
	total := 0
	for _, it := range items {
		total += it.Price * it.Quantity
	}
	return total
}

// Total applies a discount code to the subtotal. An empty code means no discount.
// The result is rounded down to whole cents.
func Total(items []Item, code string) (int, error) {
	sub := Subtotal(items)
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		return sub, nil
	}
	if code == "FREESHIP" {
		return sub, nil
	}
	pct, ok := percentOff[code]
	if !ok {
		return 0, ErrUnknownCode
	}
	return sub - sub*pct/100, nil
}

// TotalWithShipping adds delivery to Total. FREESHIP removes the delivery charge
// on orders of 50.00 or more.
func TotalWithShipping(items []Item, code string) (int, error) {
	total, err := Total(items, code)
	if err != nil {
		return 0, err
	}
	if strings.ToUpper(strings.TrimSpace(code)) == "FREESHIP" && total >= 5000 {
		return total, nil
	}
	return total + ShippingCents, nil
}
