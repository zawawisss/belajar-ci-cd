package main

type Document struct {
	ID    string `json:"id"`
	Judul string `json:"judul"`
	Tahun int    `json:"tahun"`
}

type DetailRequest struct {
	ID string `json:"id" binding:"required"`
}

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   interface{} `json:"error,omitempty"`
}
