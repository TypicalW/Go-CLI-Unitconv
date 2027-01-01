package unitconv

import (
	"math"
	"testing"
)

func TestConvert(t *testing.T) {
	tests := []struct {
		name  string
		value float64
		from  string
		to    string
		want  float64
	}{
		{"Kilometres to metres", 5, "km", "m", 5000},
		{"Metres to centimetres", 2, "m", "cm", 200},
		{"Kilograms to grams", 3, "kg", "g", 3000},
		{"Miles to kilometres", 1, "miles", "km", 1.609344},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Convert(tt.value, tt.from, tt.to)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if math.Abs(got-tt.want) > 0.000001 {
				t.Errorf("got %f, want %f", got, tt.want)
			}
		})
	}
}

func TestConvertErrors(t *testing.T) {
	_, err := Convert(10, "xyz", "km")
	if err != ErrUnknownUnit {
		t.Errorf("expected ErrUnknownUnit, got %v", err)
	}

	_, err = Convert(10, "kg", "km")
	if err != ErrIncompatibleUnits {
		t.Errorf("expected ErrIncompatibleUnits, got %v", err)
	}
}
