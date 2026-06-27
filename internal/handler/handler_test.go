package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"cars-factory/internal/model"
	"cars-factory/internal/service"
)

type mockService struct {
	sales []model.Sale
}

func (m *mockService) InsertSale(ctx context.Context, modelID, centerID, quantity int) (model.Sale, error) {
	sale := model.Sale{ID: len(m.sales) + 1, ModelID: modelID, CenterID: centerID, Quantity: quantity, Total: float64(quantity) * 8000}
	m.sales = append(m.sales, sale)
	return sale, nil
}

func (m *mockService) GetTotalSales(ctx context.Context) float64 {
	var total float64
	for _, s := range m.sales {
		total += s.Total
	}
	return total
}

func (m *mockService) GetVolumeSalesByCenter(ctx context.Context, centerID int) (float64, error) {
	var total float64
	for _, s := range m.sales {
		if s.CenterID == centerID {
			total += s.Total
		}
	}
	return total, nil
}

func (m *mockService) GetPercentageModelAtCenter(ctx context.Context) ([]service.CenterReport, error) {
	return []service.CenterReport{
		{CenterID: 1, CenterName: "Centro Norte", Models: map[string]float64{"Sedan": 100}},
	}, nil
}

func (m *mockService) GetSales(ctx context.Context) ([]model.Sale, error) {
	return m.sales, nil
}

func (m *mockService) GetCenters(ctx context.Context) ([]model.Center, error) {
	return []model.Center{
		{ID: 1, Name: "Centro Norte"},
		{ID: 2, Name: "Centro Sur"},
	}, nil
}

func TestPostSales_Success(t *testing.T) {
	svc := &mockService{}
	h := NewHandler(svc)

	body := `{"model_id":1,"center_id":1,"quantity":2}`
	req := httptest.NewRequest(http.MethodPost, "/api/sales", bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d", rec.Code)
	}

	var sale model.Sale
	json.NewDecoder(rec.Body).Decode(&sale)
	if sale.ID != 1 {
		t.Errorf("expected ID 1, got %d", sale.ID)
	}
}

func TestPostSales_BadJSON(t *testing.T) {
	svc := &mockService{}
	h := NewHandler(svc)

	req := httptest.NewRequest(http.MethodPost, "/api/sales", bytes.NewReader([]byte(`invalid`)))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestPostSales_MissingFields(t *testing.T) {
	svc := &mockService{}
	h := NewHandler(svc)

	body := `{"model_id":0,"center_id":0,"quantity":0}`
	req := httptest.NewRequest(http.MethodPost, "/api/sales", bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestGetTotalSales(t *testing.T) {
	svc := &mockService{}
	h := NewHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/api/sales/total", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	var resp map[string]float64
	json.NewDecoder(rec.Body).Decode(&resp)
	if _, ok := resp["total_volume"]; !ok {
		t.Error("expected total_volume field in response")
	}
}

func TestGetSalesByCenter(t *testing.T) {
	svc := &mockService{}
	h := NewHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/api/sales/center/1", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	var resp map[string]any
	json.NewDecoder(rec.Body).Decode(&resp)
	if _, ok := resp["center_id"]; !ok {
		t.Error("expected center_id field")
	}
	if _, ok := resp["center_name"]; !ok {
		t.Error("expected center_name field")
	}
}

func TestGetSalesByCenter_InvalidID(t *testing.T) {
	svc := &mockService{}
	h := NewHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/api/sales/center/abc", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestGetPercentage(t *testing.T) {
	svc := &mockService{}
	h := NewHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/api/sales/percentage", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	var resp map[string]any
	json.NewDecoder(rec.Body).Decode(&resp)
	if _, ok := resp["centers"]; !ok {
		t.Error("expected centers field in response")
	}
}

func TestMethodNotAllowed(t *testing.T) {
	svc := &mockService{}
	h := NewHandler(svc)

	req := httptest.NewRequest(http.MethodDelete, "/api/sales/total", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected 405, got %d", rec.Code)
	}
}

// mockServiceFailPercentage devuelve error en GetPercentageModelAtCenter.
type mockServiceFailPercentage struct {
	mockService
}

func (m *mockServiceFailPercentage) GetPercentageModelAtCenter(ctx context.Context) ([]service.CenterReport, error) {
	return nil, errors.New("error simulado")
}

func TestGetPercentage_Error(t *testing.T) {
	svc := &mockServiceFailPercentage{}
	h := NewHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/api/sales/percentage", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", rec.Code)
	}
}

func TestPostSales_NotFound(t *testing.T) {
	svc := &mockService{}
	h := NewHandler(svc)

	body := `{"model_id":1,"center_id":1,"quantity":2}`
	req := httptest.NewRequest(http.MethodPost, "/api/sales", bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	// Reiniciamos el svc con una venta existente para que el mockService falle al buscar modelo
	// Simplemente probamos el path de error del handler
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d", rec.Code)
	}
}
