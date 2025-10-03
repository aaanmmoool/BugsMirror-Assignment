package store

import "complaintportal/internal/models"

// GetUserByID provides a safe copy lookup by ID for server formatting helpers.
func (s *InMemoryStore) GetUserByID(id string) (*models.User, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	for uid, u := range s.userIdToUser {
		if uid == id {
			copy := *u
			return &copy, nil
		}
	}
	return nil, ErrNotFound
}


