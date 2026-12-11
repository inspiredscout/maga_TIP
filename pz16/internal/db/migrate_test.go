package db

import (
	"context"
	"testing"
)

func TestRejectSchema(t *testing.T) {
	if err := Migrate(context.Background(), nil, "public; DROP SCHEMA public"); err == nil {
		t.Fatal("unsafe schema accepted")
	}
}
