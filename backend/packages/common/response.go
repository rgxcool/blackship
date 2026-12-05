package common

type EmptyResponse = struct{}

type Response[T any] struct {
	Body T
}

type PaginatedResult[T any] struct {
	Items    []T `json:"items"`
	Total    int `json:"total"`
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
}
