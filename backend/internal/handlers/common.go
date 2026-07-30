package handlers

import (
	"github.com/lib/pq"
)

type pqStringArray []string

func (a *pqStringArray) Scan(src interface{}) error {
	return (*pq.StringArray)(a).Scan(src)
}
