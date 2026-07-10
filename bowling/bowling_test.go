package bowling

import "testing"

func TestBowlingScore(t *testing.T) {

	cases := []struct {
		name  string
		rolls []int
		want  int
	}{
		{
			"spec example",
			[]int{5, 3, 10, 4, 6},
			38,
		},
		{
			"single open frame",
			[]int{4, 3},
			7,
		},
		{
			"full frame",
			[]int{5, 3, 10, 4, 6, 7, 2, 10, 3, 3, 10, 10, 2, 8, 10, 5, 3},
			156,
		},
		{
			"given ref frame in test doc",
			[]int{5, 3, 10, 4, 6, 0, 0, 8, 1, 10, 10, 6, 3, 7, 2, 10, 10, 10},
			140,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := BowlingScore(c.rolls)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != c.want {
				t.Errorf("Score(%v) = %d, want %d", c.rolls, got, c.want)
			}
		})
	}
}
