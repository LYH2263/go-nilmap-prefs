package prefs

type Store struct {
	ns map[string]map[string]string
}

func New() *Store { return &Store{ns: map[string]map[string]string{}} }

func (s *Store) Set(namespace, key, val string) {
	// BUG: inner map never created
	s.ns[namespace][key] = val
}

func (s *Store) Get(namespace, key string) (string, bool) {
	m, ok := s.ns[namespace]
	if !ok {
		return "", false
	}
	v, ok := m[key]
	return v, ok
}
