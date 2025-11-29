package main

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound   = errors.New("not found")
	ErrForeignKey = errors.New("foreign key violation")
)

type Storage struct {
	pool *pgxpool.Pool
}

func NewStorage(ctx context.Context, connString string) (*Storage, error) {
	cfg, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf("parse db config: %w", err)
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("connect db: %w", err)
	}
	s := &Storage{pool: pool}
	if err := s.runMigrations(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return s, nil
}

func (s *Storage) Close() {
	if s.pool != nil {
		s.pool.Close()
	}
}

func (s *Storage) runMigrations(ctx context.Context) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS users (
		 id SERIAL PRIMARY KEY,
		 name TEXT NOT NULL,
		 surname TEXT NOT NULL,
		 birth_date TIMESTAMPTZ,
		 role INT NOT NULL,
		 registered_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS psy_tests (
		 id SERIAL PRIMARY KEY,
		 name TEXT NOT NULL,
		 description TEXT,
		 questions_count INT NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS assigned_tests (
		 id SERIAL PRIMARY KEY,
		 assigned_by_doctor_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		 assigned_to_patient_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		 test_id INT NOT NULL REFERENCES psy_tests(id) ON DELETE CASCADE,
		 assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_assigned_tests_doctor ON assigned_tests(assigned_by_doctor_id)`,
		`CREATE INDEX IF NOT EXISTS idx_assigned_tests_patient ON assigned_tests(assigned_to_patient_id)`,
		`CREATE INDEX IF NOT EXISTS idx_assigned_tests_test ON assigned_tests(test_id)`,
	}
	for _, stmt := range statements {
		if _, err := s.pool.Exec(ctx, stmt); err != nil {
			return fmt.Errorf("run migration: %w", err)
		}
	}
	return nil
}

func (s *Storage) ListUsers(ctx context.Context, filters map[string]string) ([]User, error) {
	query := `SELECT id, name, surname, birth_date, role, registered_at FROM users`
	clauses, args := buildUserClauses(filters)
	if len(clauses) > 0 {
		query += " WHERE " + strings.Join(clauses, " AND ")
	}
	query += " ORDER BY id"
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Surname, &u.BirthDate, &u.Role, &u.RegisteredAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (s *Storage) GetUser(ctx context.Context, id int) (User, error) {
	var u User
	err := s.pool.QueryRow(ctx, `SELECT id, name, surname, birth_date, role, registered_at FROM users WHERE id=$1`, id).
		Scan(&u.ID, &u.Name, &u.Surname, &u.BirthDate, &u.Role, &u.RegisteredAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return User{}, ErrNotFound
		}
		return User{}, err
	}
	return u, nil
}

func (s *Storage) CreateUser(ctx context.Context, u User) (User, error) {
	if u.RegisteredAt.IsZero() {
		u.RegisteredAt = time.Now().UTC()
	}
	err := s.pool.QueryRow(ctx,
		`INSERT INTO users (name, surname, birth_date, role, registered_at)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, name, surname, birth_date, role, registered_at`,
		u.Name, u.Surname, u.BirthDate, u.Role, u.RegisteredAt,
	).Scan(&u.ID, &u.Name, &u.Surname, &u.BirthDate, &u.Role, &u.RegisteredAt)
	if err != nil {
		return User{}, err
	}
	return u, nil
}

func (s *Storage) UpdateUser(ctx context.Context, id int, u User) (User, error) {
	if u.RegisteredAt.IsZero() {
		current, err := s.GetUser(ctx, id)
		if err != nil {
			return User{}, err
		}
		u.RegisteredAt = current.RegisteredAt
	}
	row := s.pool.QueryRow(ctx,
		`UPDATE users
			SET name=$1,
				surname=$2,
				birth_date=$3,
				role=$4,
				registered_at=$5
		  WHERE id=$6
		RETURNING id, name, surname, birth_date, role, registered_at`,
		u.Name, u.Surname, u.BirthDate, u.Role, u.RegisteredAt, id,
	)
	var updated User
	if err := row.Scan(&updated.ID, &updated.Name, &updated.Surname, &updated.BirthDate, &updated.Role, &updated.RegisteredAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return User{}, ErrNotFound
		}
		return User{}, err
	}
	return updated, nil
}

func (s *Storage) DeleteUser(ctx context.Context, id int) error {
	res, err := s.pool.Exec(ctx, `DELETE FROM users WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Storage) ListTests(ctx context.Context, filters map[string]string) ([]PsyTest, error) {
	query := `SELECT id, name, description, questions_count FROM psy_tests`
	clauses, args := buildTestClauses(filters)
	if len(clauses) > 0 {
		query += " WHERE " + strings.Join(clauses, " AND ")
	}
	query += " ORDER BY id"
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tests []PsyTest
	for rows.Next() {
		var t PsyTest
		if err := rows.Scan(&t.ID, &t.Name, &t.Description, &t.QuestionsCount); err != nil {
			return nil, err
		}
		tests = append(tests, t)
	}
	return tests, rows.Err()
}

func (s *Storage) GetTest(ctx context.Context, id int) (PsyTest, error) {
	var t PsyTest
	err := s.pool.QueryRow(ctx, `SELECT id, name, description, questions_count FROM psy_tests WHERE id=$1`, id).
		Scan(&t.ID, &t.Name, &t.Description, &t.QuestionsCount)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PsyTest{}, ErrNotFound
		}
		return PsyTest{}, err
	}
	return t, nil
}

func (s *Storage) CreateTest(ctx context.Context, t PsyTest) (PsyTest, error) {
	err := s.pool.QueryRow(ctx,
		`INSERT INTO psy_tests (name, description, questions_count)
		 VALUES ($1, $2, $3)
		 RETURNING id, name, description, questions_count`,
		t.Name, t.Description, t.QuestionsCount,
	).Scan(&t.ID, &t.Name, &t.Description, &t.QuestionsCount)
	if err != nil {
		return PsyTest{}, err
	}
	return t, nil
}

func (s *Storage) UpdateTest(ctx context.Context, id int, t PsyTest) (PsyTest, error) {
	row := s.pool.QueryRow(ctx,
		`UPDATE psy_tests
			SET name=$1,
				description=$2,
				questions_count=$3
		  WHERE id=$4
		RETURNING id, name, description, questions_count`,
		t.Name, t.Description, t.QuestionsCount, id,
	)
	var updated PsyTest
	if err := row.Scan(&updated.ID, &updated.Name, &updated.Description, &updated.QuestionsCount); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PsyTest{}, ErrNotFound
		}
		return PsyTest{}, err
	}
	return updated, nil
}

func (s *Storage) DeleteTest(ctx context.Context, id int) error {
	res, err := s.pool.Exec(ctx, `DELETE FROM psy_tests WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Storage) ListAssignedTests(ctx context.Context, filters map[string]string) ([]AssignedTest, error) {
	query := `SELECT id, assigned_by_doctor_id, assigned_to_patient_id, test_id, assigned_at FROM assigned_tests`
	clauses, args := buildAssignedClauses(filters)
	if len(clauses) > 0 {
		query += " WHERE " + strings.Join(clauses, " AND ")
	}
	query += " ORDER BY id"
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var assigned []AssignedTest
	for rows.Next() {
		var a AssignedTest
		if err := rows.Scan(&a.ID, &a.AssignedByDoctorID, &a.AssignedToPatientID, &a.TestID, &a.AssignedAt); err != nil {
			return nil, err
		}
		assigned = append(assigned, a)
	}
	return assigned, rows.Err()
}

func (s *Storage) GetAssignedTest(ctx context.Context, id int) (AssignedTest, error) {
	var a AssignedTest
	err := s.pool.QueryRow(ctx,
		`SELECT id, assigned_by_doctor_id, assigned_to_patient_id, test_id, assigned_at
		   FROM assigned_tests WHERE id=$1`, id,
	).Scan(&a.ID, &a.AssignedByDoctorID, &a.AssignedToPatientID, &a.TestID, &a.AssignedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AssignedTest{}, ErrNotFound
		}
		return AssignedTest{}, err
	}
	return a, nil
}

func (s *Storage) CreateAssignedTest(ctx context.Context, a AssignedTest) (AssignedTest, error) {
	if a.AssignedAt.IsZero() {
		a.AssignedAt = time.Now().UTC()
	}
	row := s.pool.QueryRow(ctx,
		`INSERT INTO assigned_tests (assigned_by_doctor_id, assigned_to_patient_id, test_id, assigned_at)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, assigned_by_doctor_id, assigned_to_patient_id, test_id, assigned_at`,
		a.AssignedByDoctorID, a.AssignedToPatientID, a.TestID, a.AssignedAt,
	)
	var created AssignedTest
	if err := row.Scan(&created.ID, &created.AssignedByDoctorID, &created.AssignedToPatientID, &created.TestID, &created.AssignedAt); err != nil {
		if isForeignKeyViolation(err) {
			return AssignedTest{}, ErrForeignKey
		}
		return AssignedTest{}, err
	}
	return created, nil
}

func (s *Storage) UpdateAssignedTest(ctx context.Context, id int, a AssignedTest) (AssignedTest, error) {
	if a.AssignedAt.IsZero() {
		current, err := s.GetAssignedTest(ctx, id)
		if err != nil {
			return AssignedTest{}, err
		}
		a.AssignedAt = current.AssignedAt
	}
	row := s.pool.QueryRow(ctx,
		`UPDATE assigned_tests
			SET assigned_by_doctor_id=$1,
				assigned_to_patient_id=$2,
				test_id=$3,
				assigned_at=$4
		  WHERE id=$5
		RETURNING id, assigned_by_doctor_id, assigned_to_patient_id, test_id, assigned_at`,
		a.AssignedByDoctorID, a.AssignedToPatientID, a.TestID, a.AssignedAt, id,
	)
	var updated AssignedTest
	if err := row.Scan(&updated.ID, &updated.AssignedByDoctorID, &updated.AssignedToPatientID, &updated.TestID, &updated.AssignedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AssignedTest{}, ErrNotFound
		}
		if isForeignKeyViolation(err) {
			return AssignedTest{}, ErrForeignKey
		}
		return AssignedTest{}, err
	}
	return updated, nil
}

func (s *Storage) DeleteAssignedTest(ctx context.Context, id int) error {
	res, err := s.pool.Exec(ctx, `DELETE FROM assigned_tests WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func buildUserClauses(filters map[string]string) ([]string, []interface{}) {
	clauses := make([]string, 0, len(filters))
	args := make([]interface{}, 0, len(filters))
	if v, ok := filters["id"]; ok {
		if id, err := strconv.Atoi(v); err == nil {
			args = append(args, id)
			clauses = append(clauses, fmt.Sprintf("id = $%d", len(args)))
		}
	}
	if v, ok := filters["name"]; ok {
		args = append(args, v)
		clauses = append(clauses, fmt.Sprintf("LOWER(name) = LOWER($%d)", len(args)))
	}
	if v, ok := filters["surname"]; ok {
		args = append(args, v)
		clauses = append(clauses, fmt.Sprintf("LOWER(surname) = LOWER($%d)", len(args)))
	}
	if v, ok := filters["role"]; ok {
		if role, err := strconv.Atoi(v); err == nil {
			args = append(args, role)
			clauses = append(clauses, fmt.Sprintf("role = $%d", len(args)))
		}
	}
	return clauses, args
}

func buildTestClauses(filters map[string]string) ([]string, []interface{}) {
	clauses := make([]string, 0, len(filters))
	args := make([]interface{}, 0, len(filters))
	if v, ok := filters["id"]; ok {
		if id, err := strconv.Atoi(v); err == nil {
			args = append(args, id)
			clauses = append(clauses, fmt.Sprintf("id = $%d", len(args)))
		}
	}
	if v, ok := filters["name"]; ok {
		args = append(args, v)
		clauses = append(clauses, fmt.Sprintf("LOWER(name) = LOWER($%d)", len(args)))
	}
	if v, ok := filters["questionsCount"]; ok {
		if cnt, err := strconv.Atoi(v); err == nil {
			args = append(args, cnt)
			clauses = append(clauses, fmt.Sprintf("questions_count = $%d", len(args)))
		}
	}
	return clauses, args
}

func buildAssignedClauses(filters map[string]string) ([]string, []interface{}) {
	clauses := make([]string, 0, len(filters))
	args := make([]interface{}, 0, len(filters))
	if v, ok := filters["id"]; ok {
		if id, err := strconv.Atoi(v); err == nil {
			args = append(args, id)
			clauses = append(clauses, fmt.Sprintf("id = $%d", len(args)))
		}
	}
	if v, ok := filters["assignedByDoctorId"]; ok {
		if val, err := strconv.Atoi(v); err == nil {
			args = append(args, val)
			clauses = append(clauses, fmt.Sprintf("assigned_by_doctor_id = $%d", len(args)))
		}
	}
	if v, ok := filters["assignedToPatientId"]; ok {
		if val, err := strconv.Atoi(v); err == nil {
			args = append(args, val)
			clauses = append(clauses, fmt.Sprintf("assigned_to_patient_id = $%d", len(args)))
		}
	}
	if v, ok := filters["testId"]; ok {
		if val, err := strconv.Atoi(v); err == nil {
			args = append(args, val)
			clauses = append(clauses, fmt.Sprintf("test_id = $%d", len(args)))
		}
	}
	return clauses, args
}

func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23503"
	}
	return false
}
