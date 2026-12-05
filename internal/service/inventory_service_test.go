package service

import "testing"

func TestFormatQuantity(t *testing.T) {
	cases := []struct {
		in   float64
		want string
	}{
		{0, "0"},
		{12.0, "12"},
		{2.50, "2.5"},
		{0.25, "0.25"},
		{3.336, "3.34"},
	}

	for _, tc := range cases {
		if got := formatQuantity(tc.in); got != tc.want {
			t.Fatalf("formatQuantity(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
