package common

import "testing"

func TestCalcPriceWithDiscount(t *testing.T) {
	for _, tt := range []struct {
		name     string
		price    int
		discount uint
		want     int
	}{
		{"no discount", 123, 0, 123},
		{"full discount", 123, 100, 0},
		{"below half", 101, 51, 49},
		{"above half", 101, 49, 52},
		{"tie to lower even", 101, 50, 50},
		{"tie to upper even", 103, 50, 52},
		{"negative price", -103, 50, -52},
		{"discount over 100", 101, 150, -50},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := CalcPriceWithDiscount(tt.price, tt.discount); got != tt.want {
				t.Fatalf("CalcPriceWithDiscount(%d, %d) = %d, want %d", tt.price, tt.discount, got, tt.want)
			}
		})
	}
}

func TestRoundHalfEven(t *testing.T) {
	for _, tt := range []struct{ num, den, want int }{
		{0, 3, 0}, {4, 3, 1}, {5, 3, 2}, {5, 2, 2}, {7, 2, 4},
		{-4, 3, -1}, {-5, 3, -2}, {-5, 2, -2}, {-7, 2, -4}, {-6, 3, -2},
	} {
		if got := roundHalfEven(tt.num, tt.den); got != tt.want {
			t.Errorf("roundHalfEven(%d, %d) = %d, want %d", tt.num, tt.den, got, tt.want)
		}
	}
}

func TestRoundHalfEvenRejectsNonPositiveDenominator(t *testing.T) {
	for _, den := range []int{0, -1} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("roundHalfEven(1, %d) did not panic", den)
				}
			}()
			roundHalfEven(1, den)
		}()
	}
}
