package queue

import (
	"testing"
)

func TestAddHighPriority(t *testing.T) {
	a := NewRankedQueue()

	if a.HasHighPriorityJob() {
		t.Errorf("Expected high_priority_jobs to be empty")
	}
	a.AddHighPriorityJob("high_priority_job_1")

	if a.high_priority_jobs.Front().Value != "high_priority_job_1" {
		t.Errorf("Expected high_priority_jobs to contain high_priority_job_1 but got %v", a.high_priority_jobs.Front().Value)
	}
}

func TestAddNormalJob(t *testing.T) {
	a := NewRankedQueue()

	if a.HasNormalJob() {
		t.Errorf("Expected normal_jobs to be empty")
	}

	a.AddNormalJob("normal_job_1")

	if a.normal_jobs.Front().Value != "normal_job_1" {
		t.Errorf("Expected normal_jobs to contain normal_job_1 but got %v", a.normal_jobs.Front().Value)
	}
}

func TestGetNextJob(t *testing.T) {
	a := NewRankedQueue()

	a.AddNormalJob("normal_job_1")
	a.AddHighPriorityJob("high_priority_job_1")
	job := a.GetNextJob()
	if job != "high_priority_job_1" {
		t.Errorf("Expected high_priority_job_1, got %v", job)
	}
	normal_job := a.GetNextJob()
	if normal_job != "normal_job_1" {
		t.Errorf("Expected normal_job_1, got %v", normal_job)
	}
	no_job := a.GetNextJob()
	if no_job != nil {
		t.Errorf("Expected nil, got %v", no_job)
	}
}
