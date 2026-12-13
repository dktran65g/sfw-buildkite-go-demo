// Command sfw-buildkite-go-demo is a small HTTP service whose Go modules Buildkite
// downloads through the Socket Firewall.
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func newRouter() http.Handler {
	r := chi.NewRouter()
	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Get("/id", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"id": uuid.NewString()})
	})
	// GET /stats?n=3,1,2  ->  {"count":3,"sum":6,"mean":2,"sorted":[1,2,3]}
	r.Get("/stats", func(w http.ResponseWriter, req *http.Request) {
		nums, err := parseNumbers(req.URL.Query().Get("n"))
		if err != nil || len(nums) == 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "pass numbers as ?n=1,2,3"})
			return
		}
		writeJSON(w, http.StatusOK, stats(nums))
	})
	return r
}

type statsResult struct {
	Count  int       `json:"count"`
	Sum    float64   `json:"sum"`
	Mean   float64   `json:"mean"`
	Sorted []float64 `json:"sorted"`
}

func parseNumbers(s string) ([]float64, error) {
	var nums []float64
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		f, err := strconv.ParseFloat(part, 64)
		if err != nil {
			return nil, err
		}
		nums = append(nums, f)
	}
	return nums, nil
}

func stats(nums []float64) statsResult {
	sorted := append([]float64(nil), nums...)
	sort.Float64s(sorted)
	var sum float64
	for _, n := range nums {
		sum += n
	}
	return statsResult{Count: len(nums), Sum: sum, Mean: sum / float64(len(nums)), Sorted: sorted}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

func main() {
	addr := ":8080"
	if p := os.Getenv("PORT"); p != "" {
		addr = ":" + p
	}
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, newRouter()))
}
