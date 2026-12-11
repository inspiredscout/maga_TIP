package stringsx

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestClip(t *testing.T) {
	for _, c := range []struct {
		name, s string
		max     int
		want    string
	}{{"empty", "", 2, ""}, {"zero", "hello", 0, ""}, {"negative", "hello", -1, ""}, {"equal", "hello", 5, "hello"}, {"greater", "hello", 8, "hello"}, {"cut", "hello", 3, "hel"}} {
		t.Run(c.name, func(t *testing.T) { assert.Equal(t, c.want, Clip(c.s, c.max)) })
	}
}
