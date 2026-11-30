package domain

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

type ReportStatus string

const (
	StatusPending   ReportStatus = "pending"
	StatusCompleted ReportStatus = "completed"
	StatusFailed    ReportStatus = "failed"
)

type Report struct {
	SubmissionID SubmissionID `json:"submission_id"`
	Status       ReportStatus `json:"status"`
	Assignment   string       `json:"assignment"`
	StudentName  string       `json:"student_name"`
	Success      bool         `json:"success"`
	Details      string       `json:"details"`
	ArtifactID   ArtifactID   `json:"artifact_id"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
}

func NewReport(assignment string, studentName string, artifactID ArtifactID) *Report {
	idBytes := make([]byte, 16)
	rand.Read(idBytes)
	id := SubmissionID(hex.EncodeToString(idBytes))
	return &Report{
		SubmissionID: id,
		Status:       StatusPending,
		Assignment:   assignment,
		StudentName:  studentName,
		ArtifactID:   artifactID,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
}

func (r *Report) Complete(success bool, details string) {
	r.Status = StatusCompleted
	r.Success = success
	r.Details = details
	r.UpdatedAt = time.Now()
}

func (r *Report) Fail(details string) {
	r.Status = StatusFailed
	r.Success = false
	r.Details = details
	r.UpdatedAt = time.Now()
}
