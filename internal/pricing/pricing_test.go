package pricing

import "testing"

func TestTax(t *testing.T) {
	cases := map[int]int{0: 0, 100: 8, 1000: 83, 2000: 165, 1999: 165}
	for in, want := range cases {
		if got := Tax(in); got != want {
			t.Errorf("Tax(%d) = %d, want %d", in, got, want)
		}
	}
}

func TestQuoteFor(t *testing.T) {
	q := QuoteFor(1000)
	if q.TotalCents != q.SubtotalCents+q.TaxCents || q.TotalCents != 1083 {
		t.Fatalf("QuoteFor(1000) = %+v", q)
	}
	if neg := QuoteFor(-5); neg != (Quote{}) {
		t.Fatalf("QuoteFor(-5) = %+v, want zero", neg)
	}
}

func TestLineTotal(t *testing.T) {
	if got := LineTotal(250, 3); got != 750 {
		t.Fatalf("LineTotal = %d", got)
	}
}
