package common

import "testing"

func TestCalcPriceWithDiscountUsesBankersRounding(t *testing.T) {
	tests := []struct {
		name     string
		price    int
		discount uint
		want     int
	}{
		{name: "half rounds up to even", price: 3, discount: 50, want: 2},
		{name: "half rounds down to even", price: 5, discount: 50, want: 2},
		{name: "discount and remainder", price: 999, discount: 15, want: 849},
		{name: "full discount", price: 12345, discount: 100, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CalcPriceWithDiscount(tt.price, tt.discount); got != tt.want {
				t.Fatalf("CalcPriceWithDiscount(%d, %d) = %d, want %d", tt.price, tt.discount, got, tt.want)
			}
		})
	}
}

func TestRoundHalfEvenHandlesNegativeNumbers(t *testing.T) {
	if got := roundHalfEven(-15, 10); got != -2 {
		t.Fatalf("roundHalfEven(-15, 10) = %d, want -2", got)
	}
	if got := roundHalfEven(-14, 10); got != -1 {
		t.Fatalf("roundHalfEven(-14, 10) = %d, want -1", got)
	}
}

func TestRoundHalfEvenRejectsNonPositiveDenominator(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("roundHalfEven did not panic")
		}
	}()
	roundHalfEven(1, 0)
}
