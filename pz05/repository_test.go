package main

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestFilterFindAndTransaction(t *testing.T) {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		t.Skip("DB_DSN is not set")
	}
	d, e := openDB(dsn)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { d.Close() })
	if e = migrate(d); e != nil {
		t.Fatal(e)
	}
	r := NewRepo(d)
	ctx := context.Background()
	title := fmt.Sprint("batch-", time.Now().UnixNano())
	t.Cleanup(func() { d.Exec("DELETE FROM pz05.tasks WHERE title=$1", title) })
	if e = r.CreateMany(ctx, []string{title, title}); e != nil {
		t.Fatal(e)
	}
	tasks, e := r.ListDone(ctx, false)
	if e != nil {
		t.Fatal(e)
	}
	var id int
	for _, v := range tasks {
		if v.Title == title {
			id = v.ID
		}
	}
	if id == 0 {
		t.Fatal("filtered insert missing")
	}
	got, e := r.FindByID(ctx, id)
	if e != nil || got.Title != title {
		t.Fatalf("%+v %v", got, e)
	}
	if _, e = r.FindByID(ctx, -1); e == nil {
		t.Fatal("missing id must fail")
	}
	if _, e = d.ExecContext(ctx, "UPDATE pz05.tasks SET done=true WHERE id=$1", id); e != nil {
		t.Fatal(e)
	}
	completed, e := r.ListDone(ctx, true)
	if e != nil {
		t.Fatal(e)
	}
	found := false
	for _, v := range completed {
		if !v.Done {
			t.Fatal("wrong filter")
		}
		if v.ID == id {
			found = true
		}
	}
	if !found {
		t.Fatal("completed task missing")
	}
	rollbackTitle := title + "-rollback"
	if e = r.CreateMany(ctx, []string{rollbackTitle, "invalid\x00title"}); e == nil {
		t.Fatal("invalid text must fail")
	}
	var count int
	if e = d.QueryRowContext(ctx, "SELECT count(*) FROM pz05.tasks WHERE title=$1", rollbackTitle).Scan(&count); e != nil || count != 0 {
		t.Fatalf("transaction not rolled back: %d %v", count, e)
	}
	ctx, cancel := context.WithCancel(ctx)
	cancel()
	if e = r.CreateMany(ctx, []string{title}); e == nil {
		t.Fatal("cancelled transaction succeeded")
	}
}
func TestCreateAndList(t *testing.T) {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		t.Skip("DB_DSN is not set")
	}
	db, err := openDB(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err = migrate(db); err != nil {
		t.Fatal(err)
	}
	r := NewRepo(db)
	ctx := context.Background()
	title := fmt.Sprint("test-", time.Now().UnixNano())
	id, err := r.CreateTask(ctx, title)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.ExecContext(ctx, "DELETE FROM pz05.tasks WHERE id=$1", id) })
	tasks, err := r.ListTasks(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, task := range tasks {
		if task.ID == id {
			found = task.Title == title && !task.Done && !task.CreatedAt.IsZero()
		}
	}
	if !found {
		t.Fatal("inserted task not returned")
	}
}
