package store

import (
	"context"

	"cars-factory/internal/model"
)

// Store define el contrato de acceso a datos.
// Las implementaciones concretas deben manejar su propia concurrencia.
type Store interface {
	InsertSale(ctx context.Context, sale model.Sale) (model.Sale, error)
	GetSales(ctx context.Context) ([]model.Sale, error)
	GetModels(ctx context.Context) ([]model.Model, error)
	GetCenters(ctx context.Context) ([]model.Center, error)
}
