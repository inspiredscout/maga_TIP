package mathx

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestDivide_OkAndError(t *testing.T) {
	for _, c := range []struct {
		name    string
		a, b, w int
		bad     bool
	}{{"normal", 10, 2, 5, false}, {"negative", -9, 3, -3, false}, {"truncated", 7, 2, 3, false}, {"zero numerator", 0, 4, 0, false}, {"zero divisor", 8, 0, 0, true}} {
		t.Run(c.name, func(t *testing.T) {
			got, err := Divide(c.a, c.b)
			if c.bad {
				require.Error(t, err)
				assert.ErrorIs(t, err, ErrDivideByZero)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, c.w, got)
		})
	}
}
