package work

import "testing"

func TestFib(t *testing.T) {
	for _, c := range []struct{ n, w int }{{0, 0}, {1, 1}, {2, 1}, {10, 55}, {30, 832040}} {
		if got := Fib(c.n); got != c.w {
			t.Fatalf("Fib(%d)=%d want %d", c.n, got, c.w)
		}
	}
}
func BenchmarkFib(b *testing.B) {
	for b.Loop() {
		result = Fib(30)
	}
}
func TestFibFast(t *testing.T) {
	for n := 0; n <= 30; n++ {
		if FibFast(n) != Fib(n) {
			t.Fatalf("n=%d", n)
		}
	}
}
func BenchmarkFibFast(b *testing.B) {
	for b.Loop() {
		result = FibFast(30)
	}
}

var result int
