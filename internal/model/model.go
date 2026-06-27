package model

import "time"

type Model struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Tax   float64 `json:"tax"`
}

type Center struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Sale struct {
	ID        int       `json:"id"`
	ModelID   int       `json:"model_id"`
	CenterID  int       `json:"center_id"`
	Quantity  int       `json:"quantity"`
	Total     float64   `json:"total"`
	CreatedAt time.Time `json:"created_at"`
}
