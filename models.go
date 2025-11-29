package main

import (
	"time"
)

type User struct {
	ID           int       `json:"id"`
	Name         string    `json:"name"`
	Surname      string    `json:"surname"`
	BirthDate    time.Time `json:"birthDate"`
	Role         Role      `json:"role"`
	RegisteredAt time.Time `json:"registeredAt"`
}

type PsyTest struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	QuestionsCount int    `json:"questionsCount"`
}

type AssignedTest struct {
	ID                  int       `json:"id"`
	AssignedByDoctorID  int       `json:"assignedByDoctorId"`
	AssignedToPatientID int       `json:"assignedToPatientId"`
	TestID              int       `json:"testId"`
	AssignedAt          time.Time `json:"assignedAt"`
}
