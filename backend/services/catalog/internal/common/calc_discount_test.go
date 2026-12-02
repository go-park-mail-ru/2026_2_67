package common

import (
	"fmt"
	"testing"
)

func TestCalcPriceWithDiscountUsesBankersRounding(t *testing.T) {

	tests := []struct {
		name     string
		price    int
		discount uint
		want     int
	}{
		{name: "below half", price: 1001, discount: 50, want: 500},
		{name: "half to even", price: 1011, discount: 50, want: 506},
		{name: "half to next even", price: 1031, discount: 50, want: 516},
		{name: "above half", price: 1032, discount: 50, want: 516},
		{name: "full discount", price: 999, discount: 100, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CalcPriceWithDiscount(tt.price, tt.discount); got != tt.want {
				t.Fatalf("CalcPriceWithDiscount(%d, %d) = %d, want %d", tt.price, tt.discount, got, tt.want)
			}
		})
	}
}

func TestRoundHalfEvenHandlesNegativeRemainders(t *testing.T) {
	if got := roundHalfEven(-150, 100); got != -2 {
		t.Fatalf("roundHalfEven(-150, 100) = %d, want -2", got)
	}
}

func TestRoundHalfEven(t *testing.T) {
	tests := []struct {
		name     string
		num, den int
		want     int
	}{
		{name: "below half", num: 149, den: 100, want: 1},
		{name: "above half", num: 151, den: 100, want: 2},
		{name: "odd tie rounds up", num: 150, den: 100, want: 2},
		{name: "even tie stays", num: 250, den: 100, want: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := roundHalfEven(tt.num, tt.den); got != tt.want {
				t.Fatalf("roundHalfEven(%d, %d) = %d, want %d", tt.num, tt.den, got, tt.want)
			}
		})
	}
}

func TestRoundHalfEvenPanicsForNonPositiveDenominator(t *testing.T) {
	for _, den := range []int{0, -1} {
		t.Run(fmt.Sprint(den), func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("roundHalfEven did not panic")
				}
			}()
			roundHalfEven(1, den)
		})
	}
}
