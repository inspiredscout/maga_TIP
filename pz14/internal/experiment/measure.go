package experiment

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"sync"
	"time"
	"tip/pz14/internal/httpapi"
	"tip/pz14/internal/notes"
)

func Run(ctx context.Context, dsn string, out io.Writer) error {
	db, err := notes.Open(ctx, dsn, 8)
	if err != nil {
		return err
	}
	defer db.Close()
	s := notes.Store{DB: db, Benchmark: true}
	if err = s.Migrate(ctx); err != nil {
		return err
	}
	lock, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer lock.Close()
	if _, err = lock.ExecContext(ctx, `SELECT pg_advisory_lock(140014)`); err != nil {
		return err
	}
	defer lock.ExecContext(context.Background(), `SELECT pg_advisory_unlock(140014)`)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, q := range []string{`DROP INDEX IF EXISTS pz14.bench_created_id`, `DROP INDEX IF EXISTS pz14.bench_title_gin`, `TRUNCATE pz14.benchmark_notes RESTART IDENTITY`, `INSERT INTO pz14.benchmark_notes(title,content,created_at) SELECT CASE WHEN g%1000=0 THEN 'redis' ELSE 'note' END,repeat('x',100),TIMESTAMPTZ '2025-01-01'+g*interval '1 second' FROM generate_series(1,50000) g`} {
		if _, err = tx.ExecContext(ctx, q); err != nil {
			return err
		}
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	if _, err = db.ExecContext(ctx, `ANALYZE pz14.benchmark_notes`); err != nil {
		return err
	}
	search := `SELECT id,title FROM pz14.benchmark_notes WHERE to_tsvector('simple',title) @@ plainto_tsquery('simple','redis')`
	offset := `SELECT id,title,content,created_at FROM pz14.benchmark_notes ORDER BY created_at DESC,id DESC OFFSET 40000 LIMIT 20`
	keyset := `SELECT id,title,content,created_at FROM pz14.benchmark_notes WHERE(created_at,id)<(TIMESTAMPTZ '2025-01-01'+10001*interval '1 second',10001) ORDER BY created_at DESC,id DESC LIMIT 20`
	explain := func(label, q string) error {
		fmt.Fprintln(out, label)
		rows, err := db.QueryContext(ctx, "EXPLAIN (ANALYZE,BUFFERS) "+q)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var line string
			if err = rows.Scan(&line); err != nil {
				return err
			}
			fmt.Fprintln(out, line)
		}
		return rows.Err()
	}
	if err = explain("BEFORE search", search); err != nil {
		return err
	}
	if err = explain("BEFORE OFFSET", offset); err != nil {
		return err
	}
	for _, pool := range []int{1, 8} {
		db.SetMaxOpenConns(pool + 1)
		if err = load(ctx, dsn, pool, true, out); err != nil {
			return err
		}
	}
	if _, err = db.ExecContext(ctx, `CREATE INDEX bench_created_id ON pz14.benchmark_notes(created_at,id);CREATE INDEX bench_title_gin ON pz14.benchmark_notes USING GIN(to_tsvector('simple',title));ANALYZE pz14.benchmark_notes`); err != nil {
		return err
	}
	if err = explain("AFTER search", search); err != nil {
		return err
	}
	if err = explain("AFTER keyset", keyset); err != nil {
		return err
	}
	for _, pool := range []int{1, 8} {
		if err = load(ctx, dsn, pool, false, out); err != nil {
			return err
		}
	}
	return nil
}
func load(ctx context.Context, dsn string, pool int, slow bool, out io.Writer) error {
	db, err := notes.Open(ctx, dsn, pool)
	if err != nil {
		return err
	}
	defer db.Close()
	srv := httptest.NewServer(httpapi.New(notes.Store{DB: db, Benchmark: true}))
	defer srv.Close()
	for _, scenario := range []string{"list", "batch"} {
		path := "/notes?limit=20&before=10001&offset=40000"
		if scenario == "batch" {
			path = "/batch?ids=1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20"
		}
		if slow {
			path += "&mode=slow"
		}
		for i := 0; i < 5; i++ {
			r, err := http.Get(srv.URL + path)
			if err != nil {
				return err
			}
			io.Copy(io.Discard, r.Body)
			r.Body.Close()
		}
		const count = 80
		latencies := make([]time.Duration, count)
		var wg sync.WaitGroup
		var mu sync.Mutex
		failures := 0
		start := time.Now()
		jobs := make(chan int, count)
		for i := 0; i < count; i++ {
			jobs <- i
		}
		close(jobs)
		for worker := 0; worker < 8; worker++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := range jobs {
					one := time.Now()
					req, err := http.NewRequestWithContext(ctx, "GET", srv.URL+path, nil)
					if err != nil {
						mu.Lock()
						failures++
						mu.Unlock()
						continue
					}
					resp, err := srv.Client().Do(req)
					if err != nil {
						mu.Lock()
						failures++
						mu.Unlock()
					} else {
						_, copyErr := io.Copy(io.Discard, resp.Body)
						resp.Body.Close()
						if resp.StatusCode != 200 || copyErr != nil {
							mu.Lock()
							failures++
							mu.Unlock()
						}
					}
					latencies[i] = time.Since(one)
				}
			}()
		}
		wg.Wait()
		elapsed := time.Since(start)
		sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
		stats := db.Stats()
		fmt.Fprintf(out, "scenario=%s slow=%v pool=%d requests=%d concurrency=8 RPS=%.2f p95=%s p99=%s errors=%d error_rate=%.2f%% open=%d idle=%d in_use=%d wait_count=%d wait=%s\n", scenario, slow, pool, count, float64(count)/elapsed.Seconds(), latencies[75], latencies[79], failures, float64(failures)*100/count, stats.OpenConnections, stats.Idle, stats.InUse, stats.WaitCount, stats.WaitDuration)
		if failures > 0 {
			return fmt.Errorf("load failed: %d", failures)
		}
	}
	return nil
}
