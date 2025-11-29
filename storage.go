package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

const dataDir = "data"

// In-memory stores with mutex protection. Persisted as JSON files under dataDir.
var (
	usersStore  = newStore[User]("users.json")
	testsStore  = newStore[PsyTest]("tests.json")
	assignStore = newStore[AssignedTest]("assigned_tests.json")
)

// Generic file-backed store
type fileStore[T any] struct {
	path   string
	mu     sync.Mutex
	lastID int
	items  map[int]T
}

func newStore[T any](file string) *fileStore[T] {
	p := filepath.Join(dataDir, file)
	fs := &fileStore[T]{path: p, items: make(map[int]T)}
	// ensure data dir exists
	_ = os.MkdirAll(dataDir, 0755)
	fs.load()
	return fs
}

func (s *fileStore[T]) load() {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := os.Open(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return
		}
		log.Printf("failed to open %s: %v", s.path, err)
		return
	}
	defer func() { _ = f.Close() }()
	var arr []T
	dec := json.NewDecoder(f)
	if err := dec.Decode(&arr); err != nil && err != io.EOF {
		log.Printf("failed to decode %s: %v", s.path, err)
		return
	}
	for _, v := range arr {
		m, err := toMap(v)
		if err != nil {
			continue
		}
		if idRaw, ok := m["id"]; ok {
			if idf, ok := idRaw.(float64); ok {
				id := int(idf)
				s.items[id] = v
				if id > s.lastID {
					s.lastID = id
				}
			}
		}
	}
}

// saveLocked writes the store contents to disk. It assumes s.mu is already held by the caller.
func (s *fileStore[T]) saveLocked() error {
	arr := make([]T, 0, len(s.items))
	for _, v := range s.items {
		arr = append(arr, v)
	}
	f, err := os.Create(s.path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(arr)
}

// save acquires the mutex and then delegates to saveLocked.
func (s *fileStore[T]) save() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saveLocked()
}

func (s *fileStore[T]) list() []T {
	s.mu.Lock()
	defer s.mu.Unlock()
	arr := make([]T, 0, len(s.items))
	for _, v := range s.items {
		arr = append(arr, v)
	}
	return arr
}

// Filter returns items matching all provided filters. Filters map keys should match JSON field names (e.g. "name", "id").
// Comparison semantics: string fields are matched case-insensitively for exact equality; numeric fields (decoded as float64) are compared by integer value string.
func (s *fileStore[T]) Filter(filters map[string]string) []T {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(filters) == 0 {
		arr := make([]T, 0, len(s.items))
		for _, v := range s.items {
			arr = append(arr, v)
		}
		return arr
	}
	res := make([]T, 0)
	for _, v := range s.items {
		m, err := toMap(v)
		if err != nil {
			continue
		}
		matched := true
		for fk, fv := range filters {
			val, ok := m[fk]
			if !ok {
				matched = false
				break
			}
			switch tv := val.(type) {
			case float64:
				// compare as integer string (common for JSON numbers representing IDs)
				if fmt.Sprintf("%v", int(tv)) != fv {
					matched = false
				}
			case string:
				if !strings.EqualFold(tv, fv) {
					matched = false
				}
			default:
				if fmt.Sprintf("%v", tv) != fv {
					matched = false
				}
			}
			if !matched {
				break
			}
		}
		if matched {
			res = append(res, v)
		}
	}
	return res
}

func (s *fileStore[T]) get(id int) (T, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.items[id]
	return v, ok
}

func (s *fileStore[T]) delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return false
	}
	delete(s.items, id)
	_ = s.saveLocked()
	return true
}

func (s *fileStore[T]) create(v T) (T, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastID++
	rv, err := setID(v, s.lastID)
	if err != nil {
		return v, 0, err
	}
	s.items[s.lastID] = rv
	if err := s.saveLocked(); err != nil {
		return rv, 0, err
	}
	return rv, s.lastID, nil
}

func (s *fileStore[T]) update(id int, v T) (T, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return v, fmt.Errorf("not found")
	}
	rv, err := setID(v, id)
	if err != nil {
		return v, err
	}
	s.items[id] = rv
	if err := s.saveLocked(); err != nil {
		return rv, err
	}
	return rv, nil
}

// Helpers using encoding/json to convert between struct and map[string]interface{}
func toMap(v interface{}) (map[string]interface{}, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var m map[string]interface{}
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	return m, nil
}

func setID[T any](v T, id int) (T, error) {
	m, err := toMap(v)
	if err != nil {
		return v, err
	}
	m["id"] = id
	b, err := json.Marshal(m)
	if err != nil {
		return v, err
	}
	var out T
	if err := json.Unmarshal(b, &out); err != nil {
		return v, err
	}
	return out, nil
}

func parseID(s string) (int, error) {
	if s == "" {
		return 0, errors.New("empty id")
	}
	return strconv.Atoi(s)
}
