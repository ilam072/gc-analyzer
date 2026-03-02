package rest

import (
	"fmt"
	"net/http"
	"strconv"
)

type GCController interface {
	SetPercent(p int) int
	GetPercent() int
}

type GCHandler struct {
	controller GCController
}

func NewGCHandler(controller GCController) *GCHandler {
	return &GCHandler{controller: controller}
}

func (h *GCHandler) SetGCPercent(w http.ResponseWriter, r *http.Request) {
	percentStr := r.URL.Query().Get("percent")
	if percentStr == "" {
		http.Error(w, "missing percent parameter", http.StatusBadRequest)
		return
	}

	percent, err := strconv.Atoi(percentStr)
	if err != nil {
		http.Error(w, "invalid percent value", http.StatusBadRequest)
		return
	}

	old := h.controller.SetPercent(percent)

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "GC percent changed from %d to %d\n", old, percent)
}
