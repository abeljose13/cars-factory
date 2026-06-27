# Cars Factory API

API REST para registrar ventas de automóviles y generar reportes de volumen y porcentajes.

## Requisitos

- Go 1.25.2 (configurado via `.go-version` para goenv)

## Estructura del proyecto

```
├── cmd/api/main.go              # Punto de entrada
├── data/                        # Datos mock en JSON
│   ├── models.json              # Modelos de autos con precios
│   ├── centers.json             # Centros de distribución
│   └── sales.json               # Ventas precargadas (12 de prueba)
├── internal/
│   ├── handler/handler.go       # Handlers HTTP
│   ├── model/model.go           # Structs de dominio
│   ├── service/service.go       # Lógica de negocio
│   └── store/                   # Capa de datos
│       ├── store.go             # Interfaz Store
│       └── memory_store.go      # Implementación en memoria
└── README.md
```

## Decisiones técnicas

| Decisión                    | Razón                                                              |
|-----------------------------|--------------------------------------------------------------------|
| Sin frameworks web          | `net/http` de Go 1.25 es suficiente para 4 endpoints              |
| In-memory storage           | Simple, sin dependencias externas        |
| sync.RWMutex                | Previene race conditions en concurrencia                           |
| Interfaces (Store, Service) | Permite mockear el store/service en tests                          |
| Datos desde JSON            | Separa datos de código, facilita modificar mocks sin recompilar    |
| Go 1.25.2                   | Versión especificada para el proyecto                              |

## Cómo ejecutar

```bash
# Ejecutar servidor (puerto 8080 por defecto)
go run ./cmd/api/

# O con puerto personalizado
PORT=9090 go run ./cmd/api/
```

## Endpoints

### POST /api/sales
Registra una venta.

```bash
curl -X POST http://localhost:8080/api/sales \
  -H "Content-Type: application/json" \
  -d '{"model_id": 1, "center_id": 1, "quantity": 2}'
```

Respuesta: `201 Created` con los datos de la venta.

### GET /api/sales/total
Volumen total de ventas.

```bash
curl http://localhost:8080/api/sales/total
```

Respuesta: `{"total_volume": 16000}`

### GET /api/sales/center/{id}
Volumen de ventas por centro.

```bash
curl http://localhost:8080/api/sales/center/1
```

Respuesta: `{"center_id": 1, "center_name": "Centro Norte", "total_volume": 16000}`

### GET /api/sales/percentage
Porcentaje de unidades de cada modelo por centro sobre el total global.

```bash
curl http://localhost:8080/api/sales/percentage
```

Respuesta: `{"centers": [{"center_id": 1, "center_name": "Centro Norte", "models": {"Sedan": 66.67, ...}}]}`

## Tests

```bash
# Todos los tests
go test ./... -v

# Con cobertura
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out  # Ver en navegador

# Ver cobertura en terminal
go test ./... -cover
```
