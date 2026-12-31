package storage

// Reload reads the org again after another connection has committed, and moves
// the revision that guards saves to what it read. On an error both stay.
func (s *SQLiteStore) Reload() (OrgState, error) {
	var org OrgState
	if err := s.trackUnchanged(&org); err != nil {
		return OrgState{}, err
	}
	return org, nil
}
