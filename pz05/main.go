package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"
)

func main() {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("set DB_DSN")
	}
	d, e := openDB(dsn)
	if e != nil {
		log.Fatal(e)
	}
	defer d.Close()
	if e = migrate(d); e != nil {
		log.Fatal(e)
	}
	log.Println("Connected to PostgreSQL")
	r := NewRepo(d)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	start := time.Now()
	if e = r.CreateMany(ctx, []string{"Сделать ПЗ №5", "Купить кофе", "Проверить отчёты"}); e != nil {
		log.Fatal(e)
	}
	tasks, e := r.ListTasks(ctx)
	if e != nil {
		log.Fatal(e)
	}
	for _, v := range tasks {
		fmt.Printf("#%d | %s | done=%v | %s\n", v.ID, v.Title, v.Done, v.CreatedAt.Format(time.RFC3339))
	}
	if len(tasks) > 0 {
		v, e := r.FindByID(ctx, tasks[0].ID)
		if e != nil {
			log.Fatal(e)
		}
		fmt.Printf("FindByID: %+v\n", v)
	}
	pending, e := r.ListDone(ctx, false)
	if e != nil {
		log.Fatal(e)
	}
	fmt.Printf("Pending=%d elapsed=%s pool=%+v\n", len(pending), time.Since(start), d.Stats())
}
