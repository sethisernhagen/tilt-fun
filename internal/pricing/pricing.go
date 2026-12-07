// Package pricing holds pure pricing functions shared by orders and payments.
package pricing

// TaxBasisPoints is the flat tax rate (8.25%).
const TaxBasisPoints = 825

// Quote is a price breakdown in cents.
type Quote struct {
	SubtotalCents int `json:"subtotal_cents"`
	TaxCents      int `json:"tax_cents"`
	TotalCents    int `json:"total_cents"`
}

// Tax returns the tax on amount, rounded half up to the nearest cent.
func Tax(amountCents int) int {
	return (amountCents*TaxBasisPoints + 5000) / 10000
}

// QuoteFor builds a quote for a subtotal. Negative amounts are treated as zero.
func QuoteFor(amountCents int) Quote {
	if amountCents < 0 {
		amountCents = 0
	}
	tax := Tax(amountCents)
	return Quote{SubtotalCents: amountCents, TaxCents: tax, TotalCents: amountCents + tax}
}

// LineTotal multiplies a unit price by a quantity.
func LineTotal(unitCents, qty int) int {
	return unitCents * qty
}

// devloop:touch
