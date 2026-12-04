package config

import (
	"errors"
	"strings"
)

type Env struct {
	lookup   func(key string) (string, bool)
	problems []string
}

func New(lookup func(key string) (string, bool)) *Env {
	return &Env{lookup: lookup}
}

func (e *Env) get(key string) (string, bool) {
	v, _ := e.lookup(key)
	v = strings.TrimSpace(v)
	return v, v != ""
}

func (e *Env) Invalid(key, problem string) {
	e.problems = append(e.problems, key+": "+problem)
}

func (e *Env) Err() error {
	if len(e.problems) == 0 {
		return nil
	}

	return errors.New("invalid configuration:\n " + strings.Join(e.problems, "\n "))
}
