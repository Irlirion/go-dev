package discount

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidatePercent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		percent int
		wantErr error
	}{
		{name: "zero", percent: 0},
		{name: "valid percent", percent: 10},
		{name: "maximum", percent: 100},
		{name: "below minimum", percent: -1, wantErr: ErrInvalidPercent},
		{name: "above maximum", percent: 101, wantErr: ErrInvalidPercent},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := ValidatePercent(tc.percent)
			if tc.wantErr == nil {
				require.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, tc.wantErr)
			}
		})
	}
}

func TestApply(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		price   int
		percent int
		want    int
		wantErr error
	}{
		{name: "regular discount", price: 250, percent: 20, want: 200},
		{name: "no discount", price: 250, percent: 0, want: 250},
		{name: "full discount", price: 250, percent: 100, want: 0},
		{name: "round down", price: 101, percent: 10, want: 90},
		{name: "negative price", price: -1, percent: 10, wantErr: ErrNegativePrice},
		{name: "negative percent", price: 250, percent: -1, wantErr: ErrInvalidPercent},
		{name: "percent above 100", price: 250, percent: 101, wantErr: ErrInvalidPercent},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := Apply(tc.price, tc.percent)
			if tc.wantErr == nil {
				require.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, tc.wantErr)
			}
			require.Equal(t, tc.want, got)
		})
	}
}

func TestFinalPrice(t *testing.T) {
	t.Parallel()

	validItem := Item{Price: 100, DiscountPercent: 10}
	tests := []struct {
		name    string
		items   []Item
		want    int
		wantErr error
	}{
		{name: "empty list", items: []Item{}, want: 0},
		{
			name:  "multiple valid items",
			items: []Item{validItem, {Price: 200, DiscountPercent: 25}, {Price: 50}},
			want:  290,
		},
		{
			name:    "invalid price after valid item",
			items:   []Item{validItem, {Price: -1}},
			wantErr: ErrNegativePrice,
		},
		{
			name:    "invalid discount after valid item",
			items:   []Item{validItem, {Price: 200, DiscountPercent: 101}},
			wantErr: ErrInvalidPercent,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := FinalPrice(tc.items)
			if tc.wantErr == nil {
				require.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, tc.wantErr)
			}
			require.Equal(t, tc.want, got)
		})
	}
}
