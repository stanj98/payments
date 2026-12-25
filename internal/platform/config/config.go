// Package config reads service configuration from environment variables.
package config

import "strings"

// Env reads typed values from environment variables. It doesn't stop at the
// first problem: it collects them all, so a misconfigured service reports
// everything that's wrong in one go.
type Env struct {
	lookup   func(key string) (string, bool)
	problems []string
}

// New returns an Env that reads variables with lookup, which is os.LookupEnv
// in a real service. Tests pass a function backed by a map.
func New(lookup func(key string) (string, bool)) *Env {
	return &Env{lookup: lookup}
}

// get returns a variable's true value without surrounding spaces, and whether it
// has one. A variable that is set but empty counts as unset.
func (e *Env) get(key string) (string, bool) {
	v, _ := e.lookup(key)
	v = strings.TrimSpace(v)
	return v, v != ""
}
