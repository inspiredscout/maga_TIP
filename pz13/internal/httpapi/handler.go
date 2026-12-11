package httpapi

import (
	"fmt"
	"log"
	"net/http"
	"net/http/pprof"
	"runtime"
	"strconv"
	"time"
	"tip/pz13/internal/work"
)

func New() http.Handler {
	runtime.SetBlockProfileRate(1)
	runtime.SetMutexProfileFraction(1)
	mux := http.NewServeMux()
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	mux.HandleFunc("GET /work", func(w http.ResponseWriter, r *http.Request) {
		n := 38
		if raw := r.URL.Query().Get("n"); raw != "" {
			v, err := strconv.Atoi(raw)
			if err != nil || v < 0 || v > 40 {
				http.Error(w, "n must be 0..40", 400)
				return
			}
			n = v
		}
		start := time.Now()
		fn := work.FibFast
		if r.URL.Query().Get("mode") == "slow" {
			fn = work.Fib
		}
		result := fn(n)
		log.Printf("mode=%s n=%d took=%s", r.URL.Query().Get("mode"), n, time.Since(start))
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, result)
	})
	return mux
}
