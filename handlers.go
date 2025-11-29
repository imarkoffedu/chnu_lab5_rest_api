package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

type Handler struct {
	storage *Storage
}

func NewHandler(storage *Storage) *Handler {
	return &Handler{storage: storage}
}

func jsonResponse(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func (h *Handler) Users(w http.ResponseWriter, r *http.Request) {
	idStr := ""
	if len(r.URL.Path) > len("/users/") {
		idStr = r.URL.Path[len("/users/"):]
	}

	ctx := r.Context()

	switch r.Method {
	case http.MethodGet:
		if idStr == "" || idStr == "/users" {
			filters, err := gatherFilters(r.URL.Query())
			if err != nil {
				http.Error(w, "invalid query parameter", http.StatusBadRequest)
				return
			}
			users, err := h.storage.ListUsers(ctx, filters)
			if err != nil {
				http.Error(w, "failed to fetch", http.StatusInternalServerError)
				return
			}
			jsonResponse(w, http.StatusOK, users)
			return
		}
		id, err := parseID(idStr)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		user, err := h.storage.GetUser(ctx, id)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				http.NotFound(w, r)
				return
			}
			http.Error(w, "failed to fetch", http.StatusInternalServerError)
			return
		}
		jsonResponse(w, http.StatusOK, user)
	case http.MethodPost:
		var u User
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		u.RegisteredAt = time.Now()
		user, err := h.storage.CreateUser(ctx, u)
		if err != nil {
			http.Error(w, "failed to create", http.StatusInternalServerError)
			return
		}
		jsonResponse(w, http.StatusCreated, user)
	case http.MethodPut:
		id, err := parseID(idStr)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		var u User
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		updated, err := h.storage.UpdateUser(ctx, id, u)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				http.NotFound(w, r)
				return
			}
			http.Error(w, "failed to update", http.StatusInternalServerError)
			return
		}
		jsonResponse(w, http.StatusOK, updated)
	case http.MethodDelete:
		id, err := parseID(idStr)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		if err := h.storage.DeleteUser(ctx, id); err != nil {
			if errors.Is(err, ErrNotFound) {
				http.NotFound(w, r)
				return
			}
			http.Error(w, "failed to delete", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *Handler) Tests(w http.ResponseWriter, r *http.Request) {
	idStr := ""
	if len(r.URL.Path) > len("/tests/") {
		idStr = r.URL.Path[len("/tests/"):]
	}

	ctx := r.Context()

	switch r.Method {
	case http.MethodGet:
		if idStr == "" || idStr == "/tests" {
			filters, err := gatherFilters(r.URL.Query())
			if err != nil {
				http.Error(w, "invalid query parameter", http.StatusBadRequest)
				return
			}
			tests, err := h.storage.ListTests(ctx, filters)
			if err != nil {
				http.Error(w, "failed to fetch", http.StatusInternalServerError)
				return
			}
			jsonResponse(w, http.StatusOK, tests)
			return
		}
		id, err := parseID(idStr)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		test, err := h.storage.GetTest(ctx, id)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				http.NotFound(w, r)
				return
			}
			http.Error(w, "failed to fetch", http.StatusInternalServerError)
			return
		}
		jsonResponse(w, http.StatusOK, test)
	case http.MethodPost:
		var t PsyTest
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		created, err := h.storage.CreateTest(ctx, t)
		if err != nil {
			http.Error(w, "failed to create", http.StatusInternalServerError)
			return
		}
		jsonResponse(w, http.StatusCreated, created)
	case http.MethodPut:
		id, err := parseID(idStr)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		var t PsyTest
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		updated, err := h.storage.UpdateTest(ctx, id, t)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				http.NotFound(w, r)
				return
			}
			http.Error(w, "failed to update", http.StatusInternalServerError)
			return
		}
		jsonResponse(w, http.StatusOK, updated)
	case http.MethodDelete:
		id, err := parseID(idStr)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		if err := h.storage.DeleteTest(ctx, id); err != nil {
			if errors.Is(err, ErrNotFound) {
				http.NotFound(w, r)
				return
			}
			http.Error(w, "failed to delete", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *Handler) Assigned(w http.ResponseWriter, r *http.Request) {
	idStr := ""
	if len(r.URL.Path) > len("/assigned/") {
		idStr = r.URL.Path[len("/assigned/"):]
	}

	ctx := r.Context()

	switch r.Method {
	case http.MethodGet:
		if idStr == "" || idStr == "/assigned" {
			filters, err := gatherFilters(r.URL.Query())
			if err != nil {
				http.Error(w, "invalid query parameter", http.StatusBadRequest)
				return
			}
			assigned, err := h.storage.ListAssignedTests(ctx, filters)
			if err != nil {
				http.Error(w, "failed to fetch", http.StatusInternalServerError)
				return
			}
			jsonResponse(w, http.StatusOK, assigned)
			return
		}
		id, err := parseID(idStr)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		a, err := h.storage.GetAssignedTest(ctx, id)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				http.NotFound(w, r)
				return
			}
			http.Error(w, "failed to fetch", http.StatusInternalServerError)
			return
		}
		jsonResponse(w, http.StatusOK, a)
	case http.MethodPost:
		var a AssignedTest
		if err := json.NewDecoder(r.Body).Decode(&a); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		a.AssignedAt = time.Now()
		created, err := h.storage.CreateAssignedTest(ctx, a)
		if err != nil {
			if errors.Is(err, ErrForeignKey) {
				http.Error(w, "related entity not found", http.StatusBadRequest)
				return
			}
			http.Error(w, "failed to create", http.StatusInternalServerError)
			return
		}
		jsonResponse(w, http.StatusCreated, created)
	case http.MethodPut:
		id, err := parseID(idStr)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		var a AssignedTest
		if err := json.NewDecoder(r.Body).Decode(&a); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		updated, err := h.storage.UpdateAssignedTest(ctx, id, a)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				http.NotFound(w, r)
				return
			}
			if errors.Is(err, ErrForeignKey) {
				http.Error(w, "related entity not found", http.StatusBadRequest)
				return
			}
			http.Error(w, "failed to update", http.StatusInternalServerError)
			return
		}
		jsonResponse(w, http.StatusOK, updated)
	case http.MethodDelete:
		id, err := parseID(idStr)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		if err := h.storage.DeleteAssignedTest(ctx, id); err != nil {
			if errors.Is(err, ErrNotFound) {
				http.NotFound(w, r)
				return
			}
			http.Error(w, "failed to delete", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
