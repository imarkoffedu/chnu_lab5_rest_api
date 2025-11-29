package main

import (
	"encoding/json"
	"net/http"
	"time"
)

func jsonResponse(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func handleUsers(w http.ResponseWriter, r *http.Request) {
	idStr := ""
	if len(r.URL.Path) > len("/users/") {
		idStr = r.URL.Path[len("/users/"):]
	}

	switch r.Method {
	case http.MethodGet:
		if idStr == "" || idStr == "/users" {
			// parse query params for filtering
			filters, err := gatherFilters(r.URL.Query())
			if err != nil {
				http.Error(w, "invalid query parameter", http.StatusBadRequest)
				return
			}
			res := usersStore.Filter(filters)
			jsonResponse(w, http.StatusOK, res)
			return
		}
		id, err := parseID(idStr)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		if u, ok := usersStore.get(id); ok {
			jsonResponse(w, http.StatusOK, u)
			return
		}
		http.NotFound(w, r)
	case http.MethodPost:
		var u User
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		u.RegisteredAt = time.Now()
		nu, _, err := usersStore.create(u)
		if err != nil {
			http.Error(w, "failed to create", http.StatusInternalServerError)
			return
		}
		jsonResponse(w, http.StatusCreated, nu)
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
		u2, err := usersStore.update(id, u)
		if err != nil {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		jsonResponse(w, http.StatusOK, u2)
	case http.MethodDelete:
		id, err := parseID(idStr)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		if usersStore.delete(id) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		http.NotFound(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func handleTests(w http.ResponseWriter, r *http.Request) {
	idStr := ""
	if len(r.URL.Path) > len("/tests/") {
		idStr = r.URL.Path[len("/tests/"):]
	}

	switch r.Method {
	case http.MethodGet:
		if idStr == "" || idStr == "/tests" {
			filters, err := gatherFilters(r.URL.Query())
			if err != nil {
				http.Error(w, "invalid query parameter", http.StatusBadRequest)
				return
			}
			res := testsStore.Filter(filters)
			jsonResponse(w, http.StatusOK, res)
			return
		}
		id, err := parseID(idStr)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		if t, ok := testsStore.get(id); ok {
			jsonResponse(w, http.StatusOK, t)
			return
		}
		http.NotFound(w, r)
	case http.MethodPost:
		var t PsyTest
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		nu, _, err := testsStore.create(t)
		if err != nil {
			http.Error(w, "failed to create", http.StatusInternalServerError)
			return
		}
		jsonResponse(w, http.StatusCreated, nu)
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
		t2, err := testsStore.update(id, t)
		if err != nil {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		jsonResponse(w, http.StatusOK, t2)
	case http.MethodDelete:
		id, err := parseID(idStr)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		if testsStore.delete(id) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		http.NotFound(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func handleAssigned(w http.ResponseWriter, r *http.Request) {
	idStr := ""
	if len(r.URL.Path) > len("/assigned/") {
		idStr = r.URL.Path[len("/assigned/"):]
	}

	switch r.Method {
	case http.MethodGet:
		if idStr == "" || idStr == "/assigned" {
			filters, err := gatherFilters(r.URL.Query())
			if err != nil {
				http.Error(w, "invalid query parameter", http.StatusBadRequest)
				return
			}
			res := assignStore.Filter(filters)
			jsonResponse(w, http.StatusOK, res)
			return
		}
		id, err := parseID(idStr)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		if a, ok := assignStore.get(id); ok {
			jsonResponse(w, http.StatusOK, a)
			return
		}
		http.NotFound(w, r)
	case http.MethodPost:
		var a AssignedTest
		if err := json.NewDecoder(r.Body).Decode(&a); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		// Validate IDs exist
		if _, ok := usersStore.get(a.AssignedByDoctorID); !ok {
			http.Error(w, "doctor not found", http.StatusBadRequest)
			return
		}
		if _, ok := usersStore.get(a.AssignedToPatientID); !ok {
			http.Error(w, "patient not found", http.StatusBadRequest)
			return
		}
		if _, ok := testsStore.get(a.TestID); !ok {
			http.Error(w, "test not found", http.StatusBadRequest)
			return
		}
		a.AssignedAt = time.Now()
		na, _, err := assignStore.create(a)
		if err != nil {
			http.Error(w, "failed to create", http.StatusInternalServerError)
			return
		}
		jsonResponse(w, http.StatusCreated, na)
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
		if _, err := assignStore.update(id, a); err != nil {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		jsonResponse(w, http.StatusOK, a)
	case http.MethodDelete:
		id, err := parseID(idStr)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		if assignStore.delete(id) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		http.NotFound(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
