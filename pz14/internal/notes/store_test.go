package notes

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestStore(t *testing.T) {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		t.Skip("set DB_DSN")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	db, err := Open(ctx, dsn, 4)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := Store{DB: db}
	if err = s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	title := "tdd-pz14-" + time.Now().Format("150405.000000000")
	id, err := s.Create(ctx, title, "body")
	if err != nil {
		t.Fatal(err)
	}
	defer db.ExecContext(context.Background(), "DELETE FROM pz14.notes WHERE id=$1", id)
	got, err := s.Batch(ctx, []int64{id})
	if err != nil || len(got) != 1 || got[0].Title != title {
		t.Fatalf("batch=%v err=%v", got, err)
	}
	page, err := s.List(ctx, time.Time{}, 0, 10)
	if err != nil || len(page) == 0 {
		t.Fatalf("page=%v err=%v", page, err)
	}
	if err=s.Optimize(ctx);err!=nil{t.Fatal(err)}
 next,err:=s.List(ctx,got[0].CreatedAt,got[0].ID,10);if err!=nil{t.Fatal(err)};for _,n:=range next{if !n.CreatedAt.Before(got[0].CreatedAt)&&n.ID>=id{t.Fatal("cursor repeated")}}
 if db.Stats().MaxOpenConnections != 4 {
		t.Fatal("pool limit")
	}
}
