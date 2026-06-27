package service

import (
	"context"
	"fmt"
	"log"
	"math"
	"sort"
	"time"

	"cars-factory/internal/model"
	"cars-factory/internal/store"
)

// CenterReport contiene el reporte de porcentajes de un centro.
type CenterReport struct {
	CenterID   int                `json:"center_id"`
	CenterName string             `json:"center_name"`
	Models     map[string]float64 `json:"models"`
}

// Service implementa la lógica de negocio de la aplicación.
type Service struct {
	store store.Store
}

// NewService crea un nuevo Service con el Store inyectado.
func NewService(s store.Store) *Service {
	return &Service{store: s}
}

// InsertSale valida cantidad positiva y delega la inserción al Store.
func (s *Service) InsertSale(ctx context.Context, modelID, centerID, quantity int) (model.Sale, error) {
	defer trackTime(time.Now(), "InsertSale")

	// TODO Ya se valida en el handler
	if quantity <= 0 {
		return model.Sale{}, fmt.Errorf("la cantidad debe ser mayor a 0")
	}
	return s.store.InsertSale(ctx, model.Sale{
		ModelID:  modelID,
		CenterID: centerID,
		Quantity: quantity,
	})
}

// GetTotalSales calcula el volumen total de ventas (suma de todas).
func (s *Service) GetTotalSales(ctx context.Context) float64 {
	defer trackTime(time.Now(), "GetTotalSales")

	sales, err := s.store.GetSales(ctx)
	if err != nil {
		return 0
	}
	var total float64
	for _, sale := range sales {
		total += sale.Total
	}
	return total
}

// GetVolumeSalesByCenter calcula el volumen de ventas de un centro específico.
func (s *Service) GetVolumeSalesByCenter(ctx context.Context, centerID int) (float64, error) {
	defer trackTime(time.Now(), "GetVolumeSalesByCenter")

	centers, err := s.store.GetCenters(ctx)
	if err != nil {
		return 0, err
	}
	var valid bool
	for _, c := range centers {
		if c.ID == centerID {
			valid = true
			break
		}
	}
	if !valid {
		return 0, fmt.Errorf("centro con ID %d no encontrado", centerID)
	}

	sales, err := s.store.GetSales(ctx)
	if err != nil {
		return 0, err
	}
	var total float64
	for _, sale := range sales {
		if sale.CenterID == centerID {
			total += sale.Total
		}
	}
	return total, nil
}

// GetPercentageModelAtCenter calcula el % de unidades de cada modelo
// vendido en cada centro sobre el total global de unidades.
func (s *Service) GetPercentageModelAtCenter(ctx context.Context) ([]CenterReport, error) {
	defer trackTime(time.Now(), "GetPercentageModelAtCenter")

	sales, err := s.store.GetSales(ctx)
	if err != nil {
		return nil, err
	}
	centers, err := s.store.GetCenters(ctx)
	if err != nil {
		return nil, err
	}
	models, err := s.store.GetModels(ctx)
	if err != nil {
		return nil, err
	}

	var totalUnits int
	for _, sale := range sales {
		totalUnits += sale.Quantity
	}

	unitsPorCentro := make(map[int]map[int]int)
	for _, sale := range sales {
		if unitsPorCentro[sale.CenterID] == nil {
			unitsPorCentro[sale.CenterID] = make(map[int]int)
		}
		unitsPorCentro[sale.CenterID][sale.ModelID] += sale.Quantity
	}

	modelNames := make(map[int]string)
	for _, m := range models {
		modelNames[m.ID] = m.Name
	}
	centerNames := make(map[int]string)
	for _, c := range centers {
		centerNames[c.ID] = c.Name
	}

	reports := make([]CenterReport, 0, len(centers))
	for _, c := range centers {
		report := CenterReport{
			CenterID:   c.ID,
			CenterName: centerNames[c.ID],
			Models:     make(map[string]float64),
		}
		for _, m := range models {
			units := unitsPorCentro[c.ID][m.ID]
			var percentage float64
			if totalUnits > 0 {
				percentage = (float64(units) / float64(totalUnits)) * 100
			}
			report.Models[modelNames[m.ID]] = percentage
		}
		reports = append(reports, report)
	}

	sort.Slice(reports, func(i, j int) bool {
		return reports[i].CenterID < reports[j].CenterID
	})

	for i := range reports {
		for modelName, pct := range reports[i].Models {
			reports[i].Models[modelName] = math.Round(pct*100) / 100
		}
	}

	return reports, nil
}

// GetSales devuelve todas las ventas (delegado al Store).
func (s *Service) GetSales(ctx context.Context) ([]model.Sale, error) {
	return s.store.GetSales(ctx)
}

// GetCenters devuelve todos los centros (delegado al Store).
func (s *Service) GetCenters(ctx context.Context) ([]model.Center, error) {
	return s.store.GetCenters(ctx)
}

func trackTime(start time.Time, name string) {
	log.Printf("[Service.%s] ejecutado en %s", name, time.Since(start))
}
