package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

func parsePage(c *gin.Context) int {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		return 1
	}
	return page
}

func parsePerPage(c *gin.Context) int {
	perPage, err := strconv.Atoi(c.DefaultQuery("per_page", "20"))
	if err != nil || perPage < 1 {
		return 20
	}
	if perPage > 100 {
		return 100
	}
	return perPage
}

func parseInt(c *gin.Context, key string, defaultVal int) (int, error) {
	val := c.Query(key)
	if val == "" {
		return defaultVal, nil
	}
	parsed, err := strconv.Atoi(val)
	if err != nil {
		return defaultVal, err
	}
	return parsed, nil
}

func parseFloat(c *gin.Context, key string) (float64, error) {
	val := c.Query(key)
	if val == "" {
		return 0, nil
	}
	return strconv.ParseFloat(val, 64)
}
