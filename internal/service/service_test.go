package service

import (
	"context"
	"errors"
	"testing"

	"cars-factory/internal/model"
)

type mockStore struct {
	models  []model.Model
	centers []model.Center
	sales   []model.Sale
}

func (m *mockStore) InsertSale(ctx context.Context, sale model.Sale) (model.Sale, error) {
	for _, mod := range m.models {
		if mod.ID == sale.ModelID {
			sale.ID = len(m.sales) + 1
			unitPrice := mod.Price * (1 + mod.Tax)
			sale.Total = unitPrice * float64(sale.Quantity)
			m.sales = append(m.sales, sale)
			return sale, nil
		}
	}
	return model.Sale{}, errors.New("modelo no encontrado")
}

func (m *mockStore) GetSales(ctx context.Context) ([]model.Sale, error) {
	return m.sales, nil
}

func (m *mockStore) GetModels(ctx context.Context) ([]model.Model, error) {
	return m.models, nil
}

func (m *mockStore) GetCenters(ctx context.Context) ([]model.Center, error) {
	return m.centers, nil
}

func setupMockStore() *mockStore {
	return &mockStore{
		models: []model.Model{
			{ID: 1, Name: "Sedan", Price: 8000, Tax: 0},
			{ID: 2, Name: "Sport", Price: 18200, Tax: 0.07},
		},
		centers: []model.Center{
			{ID: 1, Name: "Centro Norte"},
			{ID: 2, Name: "Centro Sur"},
		},
	}
}

func TestGetTotalSales_Empty(t *testing.T) {
	svc := NewService(setupMockStore())
	total := svc.GetTotalSales(context.Background())
	if total != 0 {
		t.Errorf("expected 0, got %.2f", total)
	}
}

func TestGetTotalSales_WithSales(t *testing.T) {
	ctx := context.Background()
	svc := NewService(setupMockStore())
	svc.InsertSale(ctx, 1, 1, 2) // Sedan * 2 = 16000
	svc.InsertSale(ctx, 2, 2, 1) // Sport con impuesto: 18200*1.07 = 19474

	total := svc.GetTotalSales(ctx)
	expected := 16000.0 + 19474.0
	if total != expected {
		t.Errorf("expected %.2f, got %.2f", expected, total)
	}
}

func TestGetVolumeSalesByCenter(t *testing.T) {
	ctx := context.Background()
	svc := NewService(setupMockStore())
	svc.InsertSale(ctx, 1, 1, 2) // Centro Norte: 16000
	svc.InsertSale(ctx, 2, 2, 1) // Centro Sur: 19474

	total, err := svc.GetVolumeSalesByCenter(ctx, 1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if total != 16000.0 {
		t.Errorf("expected 16000, got %.2f", total)
	}
}

func TestGetVolumeSalesByCenter_Invalid(t *testing.T) {
	ctx := context.Background()
	svc := NewService(setupMockStore())

	_, err := svc.GetVolumeSalesByCenter(ctx, 99)
	if err == nil {
		t.Fatal("expected error for invalid center")
	}
}

func TestGetPercentageModelAtCenter(t *testing.T) {
	ctx := context.Background()
	svc := NewService(setupMockStore())

	svc.InsertSale(ctx, 1, 1, 2)
	svc.InsertSale(ctx, 2, 2, 1)

	reports, err := svc.GetPercentageModelAtCenter(ctx)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(reports) != 2 {
		t.Fatalf("expected 2 center reports, got %d", len(reports))
	}

	if reports[0].CenterID != 1 || reports[1].CenterID != 2 {
		t.Errorf("expected order [1,2], got [%d,%d]", reports[0].CenterID, reports[1].CenterID)
	}
	pct, ok := reports[0].Models["Sedan"]
	if !ok {
		t.Fatal("expected Sedan in Centro Norte models")
	}
	if pct != 66.67 {
		t.Errorf("expected 66.67, got %f", pct)
	}
}

func TestInsertSale_InvalidQuantity(t *testing.T) {
	ctx := context.Background()
	svc := NewService(setupMockStore())

	_, err := svc.InsertSale(ctx, 1, 1, 0)
	if err == nil {
		t.Fatal("expected error for quantity 0")
	}
}

func TestGetSales(t *testing.T) {
	ctx := context.Background()
	svc := NewService(setupMockStore())
	svc.InsertSale(ctx, 1, 1, 2)

	sales, err := svc.GetSales(ctx)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(sales) != 1 {
		t.Errorf("expected 1 sale, got %d", len(sales))
	}
}

func TestGetCenters(t *testing.T) {
	ctx := context.Background()
	svc := NewService(setupMockStore())

	centers, err := svc.GetCenters(ctx)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(centers) != 2 {
		t.Errorf("expected 2 centers, got %d", len(centers))
	}
}
