package transport

import (
	"net/http"
	"strconv"
)

func Limit(r *http.Request, defaultValue, maximum int) int {
	value, err := strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil || value <= 0 {
		value = defaultValue
	}
	if maximum > 0 && value > maximum {
		value = maximum
	}
	return value
}
