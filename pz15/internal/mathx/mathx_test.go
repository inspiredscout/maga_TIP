package mathx

import "testing"

func TestSum_Table(t *testing.T) {
	for _, c := range []struct {
		name    string
		a, b, w int
	}{{"positive", 2, 3, 5}, {"negative", -4, -3, -7}, {"mixed", 10, -5, 5}, {"zero", 0, 0, 0}} {
		t.Run(c.name, func(t *testing.T) {
			if got := Sum(c.a, c.b); got != c.w {
				t.Fatalf("got %d want %d", got, c.w)
			}
		})
	}
}
func BenchmarkSum(b *testing.B) {
	for b.Loop() {
		sink = Sum(123, 456)
	}
}

var sink int
