package utils

import (
	"math"
	"strconv"

	"github.com/labstack/echo/v4"
)

type Pagination struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

func GetPagination(c echo.Context) (page int, limit int, offset int) {

	page = 1
	limit = 10

	if p := c.QueryParam("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil && v > 0 {
			page = v
		}
	}

	if l := c.QueryParam("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 && v <= 100 {
			limit = v
		}
	}

	offset = (page - 1) * limit

	return
}

func NewPagination(
	page int,
	limit int,
	total int64,
) Pagination {

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	if totalPages == 0 {
		totalPages = 1
	}

	return Pagination{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}
}
