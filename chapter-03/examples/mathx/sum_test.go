package mathx

import "testing"

func TestSum(t *testing.T) {
	tests := []struct {
		name string
		a, b int
		want int
	}{
		{"both positive", 2, 3, 5},
		{"zero", 0, 5, 5},
		{"negative", -1, 1, 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Sum(tc.a, tc.b)
			if got != tc.want {
				t.Errorf(
					"Sum(%d, %d) = %d; want %d",
					tc.a,
					tc.b,
					got,
					tc.want,
				)
			}
		})
	}
}
