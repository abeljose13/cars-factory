package store

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"cars-factory/internal/model"
)

// MemoryStore es una implementación en memoria de Store.
// Usa sync.RWMutex para proteger el slice de ventas en escrituras/lecturas concurrentes.
type MemoryStore struct {
	mu      sync.RWMutex
	models  map[int]model.Model
	centers map[int]model.Center
	sales   []model.Sale
	nextID  int
}

// NewMemoryStore crea un MemoryStore cargando datos mock desde archivos JSON.
func NewMemoryStore(modelsPath, centersPath, salesPath string) (*MemoryStore, error) {
	models, err := loadModels(modelsPath)
	if err != nil {
		return nil, fmt.Errorf("cargando modelos: %w", err)
	}
	centers, err := loadCenters(centersPath)
	if err != nil {
		return nil, fmt.Errorf("cargando centros: %w", err)
	}
	sales, err := loadSales(salesPath)
	if err != nil {
		return nil, fmt.Errorf("cargando ventas: %w", err)
	}

	modelsMap := make(map[int]model.Model, len(models))
	for _, m := range models {
		modelsMap[m.ID] = m
	}
	centersMap := make(map[int]model.Center, len(centers))
	for _, c := range centers {
		centersMap[c.ID] = c
	}

	nextID := 1
	for _, s := range sales {
		if s.ID >= nextID {
			nextID = s.ID + 1
		}
	}

	return &MemoryStore{
		models:  modelsMap,
		centers: centersMap,
		sales:   sales,
		nextID:  nextID,
	}, nil
}

func loadModels(path string) ([]model.Model, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var models []model.Model
	if err := json.Unmarshal(data, &models); err != nil {
		return nil, err
	}
	return models, nil
}

func loadCenters(path string) ([]model.Center, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var centers []model.Center
	if err := json.Unmarshal(data, &centers); err != nil {
		return nil, err
	}
	return centers, nil
}

func loadSales(path string) ([]model.Sale, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var sales []model.Sale
	if err := json.Unmarshal(data, &sales); err != nil {
		return nil, err
	}
	return sales, nil
}

// InsertSale valida los IDs, calcula el total e inserta la venta.
// El precio final se calcula como: precioBase * (1 + impuesto) * cantidad.
func (s *MemoryStore) InsertSale(ctx context.Context, sale model.Sale) (model.Sale, error) {
	defer trackTime(time.Now(), "InsertSale")

	s.mu.Lock()
	defer s.mu.Unlock()

	modelInfo := s.models[sale.ModelID]
	if _, ok := s.models[sale.ModelID]; !ok {
		return model.Sale{}, fmt.Errorf("modelo con ID %d no encontrado", sale.ModelID)
	}
	if _, ok := s.centers[sale.CenterID]; !ok {
		return model.Sale{}, fmt.Errorf("centro con ID %d no encontrado", sale.CenterID)
	}

	unitPrice := modelInfo.Price * (1 + modelInfo.Tax)
	total := unitPrice * float64(sale.Quantity)

	sale.ID = s.nextID
	s.nextID++
	sale.Total = total
	sale.CreatedAt = time.Now()

	s.sales = append(s.sales, sale)
	return sale, nil
}

// GetSales devuelve todas las ventas registradas (copia protegida).
func (s *MemoryStore) GetSales(ctx context.Context) ([]model.Sale, error) {
	defer trackTime(time.Now(), "GetSales")

	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]model.Sale, len(s.sales))
	copy(result, s.sales)
	return result, nil
}

// GetModels devuelve todos los modelos (solo lectura, sin mutex).
func (s *MemoryStore) GetModels(ctx context.Context) ([]model.Model, error) {
	defer trackTime(time.Now(), "GetModels")

	models := make([]model.Model, 0, len(s.models))
	for _, m := range s.models {
		models = append(models, m)
	}
	return models, nil
}

// GetCenters devuelve todos los centros (solo lectura, sin mutex).
func (s *MemoryStore) GetCenters(ctx context.Context) ([]model.Center, error) {
	defer trackTime(time.Now(), "GetCenters")

	centers := make([]model.Center, 0, len(s.centers))
	for _, c := range s.centers {
		centers = append(centers, c)
	}
	return centers, nil
}

// trackTime imprime el tiempo de ejecución del método.
func trackTime(start time.Time, name string) {
	log.Printf("[MemoryStore.%s] ejecutado en %s", name, time.Since(start))
}
