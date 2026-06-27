package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"cars-factory/internal/model"
	"cars-factory/internal/service"
)

// Service define el contrato que el handler necesita del service layer.
// Permite inyectar el servicio real en producción o un mock en tests.
type Service interface {
	InsertSale(ctx context.Context, modelID, centerID, quantity int) (model.Sale, error)
	GetTotalSales(ctx context.Context) float64
	GetVolumeSalesByCenter(ctx context.Context, centerID int) (float64, error)
	GetPercentageModelAtCenter(ctx context.Context) ([]service.CenterReport, error)
	GetCenters(ctx context.Context) ([]model.Center, error)
}

// Handler maneja las peticiones HTTP y delega al Service.
type Handler struct {
	svc Service
}

// NewHandler crea un nuevo Handler registrando las rutas en un ServeMux.
func NewHandler(svc Service) http.Handler {
	defer trackTime(time.Now(), "NewHandler")

	h := &Handler{svc: svc}
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/sales", h.postSale)
	mux.HandleFunc("GET /api/sales/total", h.getTotalSales)
	mux.HandleFunc("GET /api/sales/center/{id}", h.getSalesByCenter)
	mux.HandleFunc("GET /api/sales/percentage", h.getPercentage)

	return mux
}

// postSale maneja POST /api/sales — registra una nueva venta.
func (h *Handler) postSale(w http.ResponseWriter, r *http.Request) {
	defer trackTime(time.Now(), "postSale")

	var req struct {
		ModelID  int `json:"model_id"`
		CenterID int `json:"center_id"`
		Quantity int `json:"quantity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "formato JSON inválido")
		return
	}
	if req.ModelID <= 0 || req.CenterID <= 0 || req.Quantity <= 0 {
		respondError(w, http.StatusBadRequest, "model_id, center_id y quantity deben ser positivos")
		return
	}

	sale, err := h.svc.InsertSale(r.Context(), req.ModelID, req.CenterID, req.Quantity)
	if err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, sale)
}

// getTotalSales maneja GET /api/sales/total — devuelve el volumen total de ventas.
func (h *Handler) getTotalSales(w http.ResponseWriter, r *http.Request) {
	defer trackTime(time.Now(), "getTotalSales")

	total := h.svc.GetTotalSales(r.Context())
	respondJSON(w, http.StatusOK, map[string]float64{"total_volume": total})
}

// getSalesByCenter maneja GET /api/sales/center/{id} — devuelve volumen por centro.
func (h *Handler) getSalesByCenter(w http.ResponseWriter, r *http.Request) {
	defer trackTime(time.Now(), "getSalesByCenter")

	idStr := r.PathValue("id")
	centerID, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "ID de centro inválido")
		return
	}

	total, err := h.svc.GetVolumeSalesByCenter(r.Context(), centerID)
	if err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}

	centers, err := h.svc.GetCenters(r.Context())
	centerName := ""
	if err != nil {
		log.Printf("[Handler.getSalesByCenter] error obteniendo centros: %v", err)
	} else {
		for _, c := range centers {
			if c.ID == centerID {
				centerName = c.Name
				break
			}
		}
	}

	respondJSON(w, http.StatusOK, map[string]any{
		"center_id":    centerID,
		"center_name":  centerName,
		"total_volume": total,
	})
}

// getPercentage maneja GET /api/sales/percentage — devuelve % de unidades por centro/modelo.
func (h *Handler) getPercentage(w http.ResponseWriter, r *http.Request) {
	defer trackTime(time.Now(), "getPercentage")

	reports, err := h.svc.GetPercentageModelAtCenter(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]any{"centers": reports})
}

func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func trackTime(start time.Time, name string) {
	log.Printf("[Handler.%s] ejecutado en %s", name, time.Since(start))
}
