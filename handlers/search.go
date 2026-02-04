package handlers

import (
	"encoding/json"
	"flight-aggregator/constants"
	"flight-aggregator/models"
	"flight-aggregator/service"
	"net/http"
	"strconv"
)

type SearchHandler struct {
	agg *service.Aggregator
}

func NewSearchHandler(agg *service.Aggregator) *SearchHandler {
	return &SearchHandler{agg: agg}
}

func (h *SearchHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, constants.MethodNotAllowed, http.StatusMethodNotAllowed)
		return
	}

	origin := r.URL.Query().Get("origin")
	destination := r.URL.Query().Get("destination")
	date := r.URL.Query().Get("date")
	if origin == "" || destination == "" || date == "" {
		http.Error(w, constants.MissingQueryParams, http.StatusBadRequest)
		return
	}

	limit := constants.DefaultLimit
	if s := r.URL.Query().Get("limit"); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			limit = n
			if limit > constants.MaxLimit {
				limit = constants.MaxLimit
			}
		}
	}
	offset := constants.DefaultOffset
	if s := r.URL.Query().Get("offset"); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n >= 0 {
			offset = n
		}
	}

	req := models.SearchRequest{
		Origin: origin, Destination: destination, Date: date,
		Limit: limit, Offset: offset,
	}
	resp, err := h.agg.Search(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", constants.ContentTypeJSON)
	json.NewEncoder(w).Encode(resp)
}
