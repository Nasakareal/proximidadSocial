package personal

import (
	"strings"
	"unicode"
)

func nameTokens(s string) []string {
	s = strings.ToLower(s)
	s = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n").Replace(s)
	return strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

func nameDistance(a, b string) int {
	x, y := []rune(a), []rune(b)
	d := make([][]int, len(x)+1)
	for i := range d {
		d[i] = make([]int, len(y)+1)
		d[i][0] = i
	}
	for j := range d[0] {
		d[0][j] = j
	}
	for i := 1; i <= len(x); i++ {
		for j := 1; j <= len(y); j++ {
			cost := 1
			if x[i-1] == y[j-1] {
				cost = 0
			}
			d[i][j] = min(d[i-1][j]+1, d[i][j-1]+1, d[i-1][j-1]+cost)
			if i > 1 && j > 1 && x[i-1] == y[j-2] && x[i-2] == y[j-1] {
				d[i][j] = min(d[i][j], d[i-2][j-2]+1)
			}
		}
	}
	return d[len(x)][len(y)]
}

func approximateName(query, full string) bool {
	terms, words := nameTokens(query), nameTokens(full)
	if len(terms) == 0 || len(terms) > 8 || len(words) < len(terms) {
		return false
	}
	edges := make([][]int, len(terms))
	for i, t := range terms {
		n := len([]rune(t))
		if n > 40 {
			return false
		}
		limit := 0
		if n >= 4 {
			limit = 1
		}
		if n >= 8 {
			limit = 2
		}
		for j, w := range words {
			if t == w || (limit > 0 && nameDistance(t, w) <= limit) {
				edges[i] = append(edges[i], j)
			}
		}
		if len(edges[i]) == 0 {
			return false
		}
	}
	matches := make([]int, len(words))
	for j := range matches {
		matches[j] = -1
	}
	var assign func(int, []bool) bool
	assign = func(i int, seen []bool) bool {
		for _, j := range edges[i] {
			if seen[j] {
				continue
			}
			seen[j] = true
			if matches[j] < 0 || assign(matches[j], seen) {
				matches[j] = i
				return true
			}
		}
		return false
	}
	for i := range terms {
		if !assign(i, make([]bool, len(words))) {
			return false
		}
	}
	return true
}
