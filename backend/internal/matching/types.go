package matching

import (
	"strings"
)

type pqStringArray []string

func (a *pqStringArray) Scan(src interface{}) error {
	if src == nil {
		*a = []string{}
		return nil
	}
	switch s := src.(type) {
	case []byte:
		*a = parsePostgresArray(string(s))
	case string:
		*a = parsePostgresArray(s)
	}
	return nil
}

func parsePostgresArray(s string) []string {
	s = strings.Trim(s, "{}")
	if s == "" {
		return []string{}
	}
	parts := strings.Split(s, ",")
	for i, p := range parts {
		parts[i] = strings.Trim(p, `" `)
	}
	return parts
}
