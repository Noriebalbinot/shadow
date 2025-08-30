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

	if a.high_priority_jobs.Len() == 0 {
		t.Errorf("Expected high_priority_jobs to contain high_priority_job_1 but got none")
	}
}

func TestAddNormalJob(t *testing.T) {
	a := NewRankedQueue()

	if a.HasNormalJob() {
		t.Errorf("Expected normal_jobs to be empty")
	}

	a.AddNormalJob("normal_job_1")

	if a.normal_jobs.Len() == 0 {
		t.Errorf("Expected normal_jobs to contain normal_job_1 but got none")
	}
}

func TestGetNextJob(t *testing.T) {
	a := NewRankedQueue()

	a.AddNormalJob("normal_job_1")
	a.AddNormalJob("normal_job_2")
	a.AddHighPriorityJob("high_priority_job_1")
	job := a.GetNextJob()
	if job != "high_priority_job_1" {
		t.Errorf("Expected high_priority_job_1, got %v", job)
	}
	normal_job := a.GetNextJob()
	if normal_job != "normal_job_1" {
		t.Errorf("Expected normal_job_1, got %v", normal_job)
	}
	normal_job2 := a.GetNextJob()
	if normal_job2 != "normal_job_2" {
		t.Errorf("Expected normal_job_2, got %v", normal_job2)
	}
	no_job := a.GetNextJob()
	if no_job != nil {
		t.Errorf("Expected nil, got %v", no_job)
	}
}

func TestBeforeAddNormal(t *testing.T) {
	a := NewRankedQueue()
	var beforeAddCalled bool
	a.setBeforeAddNormal(func() {
		beforeAddCalled = true
	})
	a.AddNormalJob("normal_job_1")
	if !beforeAddCalled {
		t.Errorf("Expected beforeAddNormal to be called")
	}
}

func TestAfterAddNormal(t *testing.T) {
	a := NewRankedQueue()
	var afterAddCalled bool
	a.setAfterAddNormal(func() {
		afterAddCalled = true
	})
	a.AddNormalJob("normal_job_1")
	if !afterAddCalled {
		t.Errorf("Expected afterAddNormal to be called")
	}
}

func TestBeforeAddHighPriority(t *testing.T) {
	a := NewRankedQueue()
	var beforeAddCalled bool
	a.setBeforeAddHighPriority(func() {
		beforeAddCalled = true
	})
	a.AddHighPriorityJob("high_priority_job_1")
	if !beforeAddCalled {
		t.Errorf("Expected beforeAddHighPriority to be called")
	}
}

func TestAfterAddHighPriority(t *testing.T) {
	a := NewRankedQueue()
	var afterAddCalled bool
	a.setAfterAddHighPriority(func() {
		afterAddCalled = true
	})
	a.AddHighPriorityJob("high_priority_job_1")
	if !afterAddCalled {
		t.Errorf("Expected afterAddHighPriority to be called")
	}
}
