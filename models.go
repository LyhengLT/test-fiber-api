package main

type Destination struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	Country     string   `json:"country"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	CostPerDay  float64  `json:"cost_per_day"`
	IsRemote    bool     `json:"is_remote"`
}

type CreateDestinationInput struct {
	Name        string   `json:"name"`
	Country     string   `json:"country"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	CostPerDay  float64  `json:"cost_per_day"`
	IsRemote    bool     `json:"is_remote"`
}

type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Count   int         `json:"count,omitempty"`
}
