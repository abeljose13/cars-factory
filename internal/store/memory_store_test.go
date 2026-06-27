package store

import (
	"context"
	"os"
	"testing"

	"cars-factory/internal/model"
)

func setupTestData(t *testing.T) (string, string, string) {
	t.Helper()
	models := `[{"id":1,"name":"Sedan","price":8000,"tax":0},{"id":2,"name":"Sport","price":18200,"tax":0.07}]`
	centers := `[{"id":1,"name":"Centro Norte"},{"id":2,"name":"Centro Sur"}]`
	sales := `[]`

	modelsFile, _ := os.CreateTemp(t.TempDir(), "models.json")
	centersFile, _ := os.CreateTemp(t.TempDir(), "centers.json")
	salesFile, _ := os.CreateTemp(t.TempDir(), "sales.json")

	os.WriteFile(modelsFile.Name(), []byte(models), 0644)
	os.WriteFile(centersFile.Name(), []byte(centers), 0644)
	os.WriteFile(salesFile.Name(), []byte(sales), 0644)

	return modelsFile.Name(), centersFile.Name(), salesFile.Name()
}

func TestNewMemoryStore(t *testing.T) {
	mf, cf, sf := setupTestData(t)
	s, err := NewMemoryStore(mf, cf, sf)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if s == nil {
		t.Fatal("expected non-nil store")
	}
}

func TestInsertSale_Valid(t *testing.T) {
	mf, cf, sf := setupTestData(t)
	s, _ := NewMemoryStore(mf, cf, sf)

	sale, err := s.InsertSale(context.Background(), model.Sale{
		ModelID:  1,
		CenterID: 1,
		Quantity: 2,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if sale.ID != 1 {
		t.Errorf("expected ID 1, got %d", sale.ID)
	}
	expectedTotal := 8000.0 * 2
	if sale.Total != expectedTotal {
		t.Errorf("expected total %.2f, got %.2f", expectedTotal, sale.Total)
	}
}

func TestInsertSale_InvalidModel(t *testing.T) {
	mf, cf, sf := setupTestData(t)
	s, _ := NewMemoryStore(mf, cf, sf)

	_, err := s.InsertSale(context.Background(), model.Sale{
		ModelID:  99,
		CenterID: 1,
		Quantity: 1,
	})
	if err == nil {
		t.Fatal("expected error for invalid model")
	}
}

func TestInsertSale_InvalidCenter(t *testing.T) {
	mf, cf, sf := setupTestData(t)
	s, _ := NewMemoryStore(mf, cf, sf)

	_, err := s.InsertSale(context.Background(), model.Sale{
		ModelID:  1,
		CenterID: 99,
		Quantity: 1,
	})
	if err == nil {
		t.Fatal("expected error for invalid center")
	}
}

func TestInsertSale_SportTax(t *testing.T) {
	mf, cf, sf := setupTestData(t)
	s, _ := NewMemoryStore(mf, cf, sf)

	sale, err := s.InsertSale(context.Background(), model.Sale{
		ModelID:  2, // Sport con 7% de impuesto extra
		CenterID: 1,
		Quantity: 1,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	expectedTotal := 18200.0 * 1.07
	if sale.Total != expectedTotal {
		t.Errorf("expected total %.2f, got %.2f", expectedTotal, sale.Total)
	}
}

func TestGetSales(t *testing.T) {
	mf, cf, sf := setupTestData(t)
	s, _ := NewMemoryStore(mf, cf, sf)
	s.InsertSale(context.Background(), model.Sale{ModelID: 1, CenterID: 1, Quantity: 1})
	s.InsertSale(context.Background(), model.Sale{ModelID: 2, CenterID: 2, Quantity: 3})

	sales, err := s.GetSales(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(sales) != 2 {
		t.Errorf("expected 2 sales, got %d", len(sales))
	}
}

func TestGetModels(t *testing.T) {
	mf, cf, sf := setupTestData(t)
	s, _ := NewMemoryStore(mf, cf, sf)

	models, err := s.GetModels(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(models) != 2 {
		t.Errorf("expected 2 models, got %d", len(models))
	}
}

func TestGetCenters(t *testing.T) {
	mf, cf, sf := setupTestData(t)
	s, _ := NewMemoryStore(mf, cf, sf)

	centers, err := s.GetCenters(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(centers) != 2 {
		t.Errorf("expected 2 centers, got %d", len(centers))
	}
}

func TestNewMemoryStore_InvalidModelsPath(t *testing.T) {
	_, err := NewMemoryStore("/nonexistent/models.json", "/nonexistent/centers.json", "/nonexistent/sales.json")
	if err == nil {
		t.Fatal("expected error for invalid path")
	}
}

func TestNewMemoryStore_InvalidJSON(t *testing.T) {
	invalidFile := t.TempDir() + "/invalid.json"
	if err := os.WriteFile(invalidFile, []byte("{invalid}"), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := NewMemoryStore(invalidFile, invalidFile, invalidFile)
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}
