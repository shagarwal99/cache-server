package api

import (
	"cache-server/cache"
	"cache-server/lfu"
	"cache-server/lru"
	"cache-server/response"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
)

type Handler struct {
	cache           cache.Cache
	mu              sync.RWMutex
	currentStrategy string
}

type RegisterCache struct {
	Key   string `json:"key"`
	Value any    `json:"value"`
}

type SwitchStrategy struct {
	Type     string `json:"type"`
	Capacity int    `json:"capacity"`
}

func NewHandler(c cache.Cache, strat string) *Handler {
	handler := &Handler{cache: c, currentStrategy: strat}
	return handler
}

func (h *Handler) GetHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	key := r.PathValue("key")
	h.mu.RLock()
	defer h.mu.RUnlock()

	val, ok := h.cache.Get(key)

	res := response.ApiResponse{}

	if !ok {
		res.Message = "Value not present against the key"
		w.WriteHeader(http.StatusNotFound)
	} else {
		res.Data = val
		res.Message = "Value fetched successfully"
	}

	json.NewEncoder(w).Encode(res)
}

func (h *Handler) PutHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var response response.ApiResponse
	var body RegisterCache
	err := json.NewDecoder(r.Body).Decode(&body)

	if err != nil {
		response.Message = "Invalid body provided"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	h.cache.Put(body.Key, body.Value)

	response.Message = "Cache value added successfully"
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) DeleteHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	key := r.PathValue("key")
	var response response.ApiResponse

	h.mu.Lock()
	defer h.mu.Unlock()

	success := h.cache.Delete(key)

	if !success {
		response.Message = "The requested key has not been registered in the cache system"
		w.WriteHeader(http.StatusNotFound)
	} else {
		response.Message = "Cache value successfully deleted"
	}

	json.NewEncoder(w).Encode(response)
}

func (h *Handler) SwitchStrategyHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var response response.ApiResponse
	var body SwitchStrategy

	err := json.NewDecoder(r.Body).Decode(&body)

	if err != nil {
		response.Message = "Invalid body provided"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	if strings.EqualFold(body.Type, h.currentStrategy) {
		response.Message = "Requested strategy is already active"
		json.NewEncoder(w).Encode(response)
		return
	} else {
		if strings.ToLower(body.Type) == "lru" {
			h.cache = lru.NewLRUCache(body.Capacity)
			h.currentStrategy = "LRU"
		} else {
			h.cache = lfu.NewLFUCache(body.Capacity)
			h.currentStrategy = "LFU"
		}
	}

	response.Message = "Caching strategy switched successfully"
	json.NewEncoder(w).Encode(response)
}
