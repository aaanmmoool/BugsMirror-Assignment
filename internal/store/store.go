package store

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"

	"complaintportal/internal/models"
)

var (
	ErrNotFound       = errors.New("not found")
	ErrUnauthorized   = errors.New("unauthorized")
	ErrForbidden      = errors.New("forbidden")
	ErrInvalidInput   = errors.New("invalid input")
)

type InMemoryStore struct {
	mutex            sync.RWMutex
	userIdToUser     map[string]*models.User
	secretToUser     map[string]*models.User
	complaintIdToObj map[string]*models.Complaint
}

func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		userIdToUser:     make(map[string]*models.User),
		secretToUser:     make(map[string]*models.User),
		complaintIdToObj: make(map[string]*models.Complaint),
	}
}

func generateId(prefix string) string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%s_%s", prefix, hex.EncodeToString(b))
}

func generateSecret() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// CreateUser creates a new user and returns it.
func (s *InMemoryStore) CreateUser(name, email string, isAdmin bool) (*models.User, error) {
	if name == "" || email == "" {
		return nil, ErrInvalidInput
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()

	user := &models.User{
		ID:         generateId("usr"),
		SecretCode: generateSecret(),
		Name:       name,
		Email:      email,
		IsAdmin:    isAdmin,
		Complaints: []models.Complaint{},
	}

	s.userIdToUser[user.ID] = user
	s.secretToUser[user.SecretCode] = user
	return user, nil
}

func (s *InMemoryStore) GetUserBySecret(secret string) (*models.User, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	user, ok := s.secretToUser[secret]
	if !ok {
		return nil, ErrNotFound
	}
	return user, nil
}

func (s *InMemoryStore) SubmitComplaint(user *models.User, title, summary string, rating int) (*models.Complaint, error) {
	if title == "" || summary == "" || rating < 1 || rating > 5 {
		return nil, ErrInvalidInput
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()

	complaint := &models.Complaint{
		ID:        generateId("cmp"),
		Title:     title,
		Summary:   summary,
		Rating:    rating,
		UserID:    user.ID,
		Resolved:  false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	s.complaintIdToObj[complaint.ID] = complaint
	// append to user's complaints snapshot
	user.Complaints = append(user.Complaints, *complaint)

	return complaint, nil
}

func (s *InMemoryStore) GetComplaintsForUser(user *models.User) ([]models.Complaint, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	// return a copy to avoid races
	list := make([]models.Complaint, 0, len(user.Complaints))
	for _, c := range user.Complaints {
		list = append(list, c)
	}
	return list, nil
}

func (s *InMemoryStore) GetAllComplaints() ([]models.Complaint, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	list := make([]models.Complaint, 0, len(s.complaintIdToObj))
	for _, c := range s.complaintIdToObj {
		list = append(list, *c)
	}
	return list, nil
}

func (s *InMemoryStore) ViewComplaint(requestor *models.User, complaintID string) (*models.Complaint, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	cmp, ok := s.complaintIdToObj[complaintID]
	if !ok {
		return nil, ErrNotFound
	}
	if requestor.IsAdmin || cmp.UserID == requestor.ID {
		copy := *cmp
		return &copy, nil
	}
	return nil, ErrForbidden
}

func (s *InMemoryStore) ResolveComplaint(admin *models.User, complaintID string) (*models.Complaint, error) {
	if !admin.IsAdmin {
		return nil, ErrForbidden
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	cmp, ok := s.complaintIdToObj[complaintID]
	if !ok {
		return nil, ErrNotFound
	}
	cmp.Resolved = true
	cmp.UpdatedAt = time.Now()
	// Also update the snapshot in the user's list
	if user, ok := s.userIdToUser[cmp.UserID]; ok {
		for i := range user.Complaints {
			if user.Complaints[i].ID == cmp.ID {
				user.Complaints[i].Resolved = true
				user.Complaints[i].UpdatedAt = cmp.UpdatedAt
				break
			}
		}
	}
	return cmp, nil
}


