package experiment

import (
	"bytes"
	"context"
	"os"
	"strings"
	"testing"
	"time"
"reflect"
"tip/pz14/internal/notes"
)

func TestExperiment(t *testing.T) {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		t.Skip("set DB_DSN")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	var out bytes.Buffer
	if err := Run(ctx, dsn, &out); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	for _, word := range []string{"Seq Scan", "Index", "p95", "p99", "RPS", "errors=0", "pool=1", "pool=8"} {
		if !strings.Contains(text, word) {
			t.Errorf("missing %q", word)
		}
	}
	db,err:=notes.Open(ctx,dsn,4);if err!=nil{t.Fatal(err)};defer db.Close();s:=notes.Store{DB:db,Benchmark:true}
 old,err:=s.Page(ctx,0,40000,20,true);if err!=nil{t.Fatal(err)};current,err:=s.Page(ctx,10001,0,20,false);if err!=nil{t.Fatal(err)};if len(old)!=20||!reflect.DeepEqual(old,current){t.Fatalf("pagination mismatch old=%v new=%v",old,current)}
 t.Log("\n" + text)
}
