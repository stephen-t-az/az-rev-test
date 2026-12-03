package store

// Stats summarises the store contents.
type Stats struct {
	Keys       int
	Expiring   int
	TotalBytes int
}

// Stats returns a point-in-time summary.
func (s *Store) Stats() Stats {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var st Stats
	for k, e := range s.data {
		st.Keys++
		if !e.expiresAt.IsZero() {
			st.Expiring++
		}
		st.TotalBytes += len(k) + len(e.value)
	}
	return st
}
