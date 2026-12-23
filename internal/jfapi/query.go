package jfapi

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// query holds the parameters of a request by lower-case name, because clients do not agree on case.
type query map[string][]string

func queryOf(r *http.Request) query { return lowerKeys(r.URL.Query()) }

func lowerKeys(values url.Values) query {
	q := query{}
	for name, v := range values {
		name = strings.ToLower(name)
		q[name] = append(q[name], v...)
	}
	return q
}

func (q query) get(name string) string {
	if v := q[name]; len(v) > 0 {
		return v[0]
	}
	return ""
}

// list reads a parameter given as a comma list, as repeats, or as both.
func (q query) list(name string) []string {
	var out []string
	for _, v := range q[name] {
		for _, part := range strings.Split(v, ",") {
			if part = strings.TrimSpace(part); part != "" {
				out = append(out, part)
			}
		}
	}
	return out
}

// set is list as a lower-case set.
func (q query) set(name string) map[string]bool {
	out := map[string]bool{}
	for _, v := range q.list(name) {
		out[strings.ToLower(v)] = true
	}
	return out
}

// flag reads a boolean. given is false when it is missing or not a boolean.
func (q query) flag(name string) (value, given bool) {
	v, err := strconv.ParseBool(strings.ToLower(q.get(name)))
	return v, err == nil
}

// number reads a number of at least zero, or returns fallback.
func (q query) number(name string, fallback int) int {
	n, err := strconv.Atoi(q.get(name))
	if err != nil || n < 0 {
		return fallback
	}
	return n
}

func itoa(n int) string { return strconv.Itoa(n) }
