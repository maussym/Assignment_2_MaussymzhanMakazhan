package server

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/maussym/Assignment_2_MaussymzhanMakazhan/model"
	"github.com/maussym/Assignment_2_MaussymzhanMakazhan/store"
)

type API struct {
	data     *store.Store[string, string]
	requests atomic.Uint64
	started  time.Time
}

func New() *API {
	return &API{data: store.New[string, string](), started: time.Now()}
}

func (api *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /data", api.set)
	mux.HandleFunc("GET /data", api.list)
	mux.HandleFunc("GET /data/{key}", api.get)
	mux.HandleFunc("DELETE /data/{key}", api.remove)
	mux.HandleFunc("GET /stats", api.showStats)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		api.requests.Add(1)
		mux.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

func (api *API) set(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "could not read request body", http.StatusBadRequest)
		return
	}
	var pair model.Pair
	if json.Unmarshal(body, &pair) != nil || strings.TrimSpace(pair.Key) == "" || strings.TrimSpace(pair.Value) == "" {
		http.Error(w, "provide a JSON object with a non-empty key and value", http.StatusBadRequest)
		return
	}
	api.data.Set(pair.Key, pair.Value)
	writeJSON(w, http.StatusCreated, pair)
}

func (api *API) list(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, api.data.Snapshot())
}

func (api *API) get(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	value, found := api.data.Get(key)
	if !found {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, http.StatusOK, model.Pair{Key: key, Value: value})
}

func (api *API) remove(w http.ResponseWriter, r *http.Request) {
	if !api.data.Delete(r.PathValue("key")) {
		http.NotFound(w, r)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (api *API) Stats() model.Stats {
	return model.Stats{
		Requests:      api.requests.Load(),
		Keys:          api.data.Len(),
		UptimeSeconds: int64(time.Since(api.started) / time.Second),
	}
}

func (api *API) showStats(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, api.Stats())
}
