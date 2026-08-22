package codec

import (
	"net/url"
	"strconv"
)

type Query struct {
	State  string
	Limit  int
	Offset int
}

func ParseQuery(values url.Values) Query {
	limit, _ := strconv.Atoi(values.Get("limit"))
	offset, _ := strconv.Atoi(values.Get("offset"))
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	return Query{State: values.Get("state"), Limit: limit, Offset: offset}
}
func Page[T any](items []T, query Query) []T {
	if query.Offset >= len(items) {
		return []T{}
	}
	end := query.Offset + query.Limit
	if end > len(items) {
		end = len(items)
	}
	return items[query.Offset:end]
}
