package server

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"complaintportal/internal/models"
	"complaintportal/internal/store"
)

type Server struct {
	mux   *http.ServeMux
	store *store.InMemoryStore
}

func New() *Server {
	s := &Server{
		mux:   http.NewServeMux(),
		store: store.NewInMemoryStore(),
	}

	// Create default admin
	admin, err := s.store.CreateUser("Administrator", "admin@example.com", true)
	if err != nil {
		log.Println("failed to create default admin:", err)
	} else {
		log.Println("Default admin secret:", admin.SecretCode)
	}

	s.routes()
	return s
}

func (s *Server) Mux() *http.ServeMux { return s.mux }

func (s *Server) routes() {
	s.mux.HandleFunc("/register", s.handleRegister)
	s.mux.HandleFunc("/login", s.handleLogin)
	s.mux.HandleFunc("/submitComplaint", s.auth(s.handleSubmitComplaint))
	s.mux.HandleFunc("/getAllComplaintsForUser", s.auth(s.handleGetAllComplaintsForUser))
	s.mux.HandleFunc("/getAllComplaintsForAdmin", s.authAdmin(s.handleGetAllComplaintsForAdmin))
	s.mux.HandleFunc("/viewComplaint", s.auth(s.handleViewComplaint))
	s.mux.HandleFunc("/resolveComplaint", s.authAdmin(s.handleResolveComplaint))
}

func (s *Server) writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) error(w http.ResponseWriter, status int, msg string) {
	s.writeJSON(w, status, map[string]string{"error": msg})
}

// auth middleware checks Authorization: Bearer <secret>
func (s *Server) auth(next func(http.ResponseWriter, *http.Request, *models.User)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := s.authenticate(r)
		if err != nil {
			s.error(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		next(w, r, user)
	}
}

func (s *Server) authAdmin(next func(http.ResponseWriter, *http.Request, *models.User)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := s.authenticate(r)
		if err != nil || !user.IsAdmin {
			s.error(w, http.StatusForbidden, "forbidden")
			return
		}
		next(w, r, user)
	}
}

func (s *Server) authenticate(r *http.Request) (*models.User, error) {
	auth := r.Header.Get("Authorization")
	parts := strings.SplitN(auth, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return nil, store.ErrUnauthorized
	}
	secret := strings.TrimSpace(parts[1])
	return s.store.GetUserBySecret(secret)
}

// Handlers

type registerRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.error(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.error(w, http.StatusBadRequest, "invalid json")
		return
	}
	user, err := s.store.CreateUser(req.Name, req.Email, false)
	if err != nil {
		s.error(w, http.StatusBadRequest, err.Error())
		return
	}
	s.writeJSON(w, http.StatusCreated, user)
	return
}

type loginRequest struct {
	SecretCode string `json:"secretCode"`
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.error(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.error(w, http.StatusBadRequest, "invalid json")
		return
	}
	user, err := s.store.GetUserBySecret(req.SecretCode)
	if err != nil {
		s.error(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	s.writeJSON(w, http.StatusOK, user)
}

type submitComplaintRequest struct {
	Title   string `json:"title"`
	Summary string `json:"summary"`
	Rating  int    `json:"rating"`
}

func (s *Server) handleSubmitComplaint(w http.ResponseWriter, r *http.Request, user *models.User) {
	if r.Method != http.MethodPost {
		s.error(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req submitComplaintRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.error(w, http.StatusBadRequest, "invalid json")
		return
	}
	cmp, err := s.store.SubmitComplaint(user, req.Title, req.Summary, req.Rating)
	if err != nil {
		s.error(w, http.StatusBadRequest, err.Error())
		return
	}
	s.writeJSON(w, http.StatusCreated, cmp)
}

func (s *Server) handleGetAllComplaintsForUser(w http.ResponseWriter, r *http.Request, user *models.User) {
	if r.Method != http.MethodGet {
		s.error(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	list, err := s.store.GetComplaintsForUser(user)
	if err != nil {
		s.error(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.writeJSON(w, http.StatusOK, list)
}

type adminComplaintView struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	UserName string `json:"userName"`
	UserID   string `json:"userId"`
	Resolved bool   `json:"resolved"`
}

func (s *Server) handleGetAllComplaintsForAdmin(w http.ResponseWriter, r *http.Request, admin *models.User) {
	if r.Method != http.MethodGet {
		s.error(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	list, err := s.store.GetAllComplaints()
	if err != nil {
		s.error(w, http.StatusInternalServerError, err.Error())
		return
	}
	views := make([]adminComplaintView, 0, len(list))
	for _, c := range list {
		u, err := s.store.GetUserBySecret(admin.SecretCode) // temporary holder for type; will map by ID below
		_ = u
		// find user name by id (safe read via helper)
		userName := ""
		if userObj := s.lookupUserByID(c.UserID); userObj != nil {
			userName = userObj.Name
		}
		views = append(views, adminComplaintView{ID: c.ID, Title: c.Title, UserName: userName, UserID: c.UserID, Resolved: c.Resolved})
	}
	s.writeJSON(w, http.StatusOK, views)
}

func (s *Server) lookupUserByID(id string) *models.User {
	// internal helper using store internal maps via exported methods not available; instead, scan admin's view list
	// As we have no direct method, we will iterate through users via a protected snapshot function. For simplicity, add a small hack:
	return s.storeUnsafeLookupUserByID(id)
}

// storeUnsafeLookupUserByID is a narrow adapter; kept internal to server package.
func (s *Server) storeUnsafeLookupUserByID(id string) *models.User {
	// We keep it simple and safe by asking the store to provide a copy when needed.
	return s.storeSnapshotUserByID(id)
}

// snapshot-based helper
func (s *Server) storeSnapshotUserByID(id string) *models.User {
	// As we cannot import additional packages or expose internals, add a small method on store to get user by id.
	// We will add that method in the store package.
	user, _ := s.store.GetUserByID(id)
	return user
}

type viewRequest struct {
	ComplaintID string `json:"complaintId"`
}

func (s *Server) handleViewComplaint(w http.ResponseWriter, r *http.Request, user *models.User) {
	if r.Method != http.MethodPost {
		s.error(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req viewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.error(w, http.StatusBadRequest, "invalid json")
		return
	}
	cmp, err := s.store.ViewComplaint(user, req.ComplaintID)
	if err != nil {
		status := http.StatusForbidden
		if err == store.ErrNotFound {
			status = http.StatusNotFound
		}
		s.error(w, status, err.Error())
		return
	}
	s.writeJSON(w, http.StatusOK, cmp)
}

type resolveRequest struct {
	ComplaintID string `json:"complaintId"`
}

func (s *Server) handleResolveComplaint(w http.ResponseWriter, r *http.Request, admin *models.User) {
	if r.Method != http.MethodPost {
		s.error(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req resolveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.error(w, http.StatusBadRequest, "invalid json")
		return
	}
	cmp, err := s.store.ResolveComplaint(admin, req.ComplaintID)
	if err != nil {
		status := http.StatusForbidden
		if err == store.ErrNotFound {
			status = http.StatusNotFound
		} else if err == store.ErrForbidden {
			status = http.StatusForbidden
		} else {
			status = http.StatusBadRequest
		}
		s.error(w, status, err.Error())
		return
	}
	s.writeJSON(w, http.StatusOK, cmp)
}


