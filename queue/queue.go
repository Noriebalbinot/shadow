package queue

import (
	"container/list"
	"sync"
)

type RankedQueue struct {
	normal_jobs           list.List
	high_priority_jobs    list.List
	beforeAddHighPriority func()
	afterAddHighPriority  func()
	beforeAddNormal       func()
	afterAddNormal        func()
	lock                  sync.Mutex
}

func NewRankedQueue() *RankedQueue {
	return &RankedQueue{
		normal_jobs:           *list.New(),
		high_priority_jobs:    *list.New(),
		beforeAddHighPriority: nil,
		afterAddHighPriority:  nil,
		beforeAddNormal:       nil,
		afterAddNormal:        nil,
		lock:                  sync.Mutex{},
	}
}

func (a *RankedQueue) AddNormalJob(job interface{}) {
	a.lock.Lock()
	defer a.lock.Unlock()
	if a.beforeAddNormal != nil {
		a.beforeAddNormal()
	}
	a.normal_jobs.PushFront(job)
	if a.afterAddNormal != nil {
		a.afterAddNormal()
	}
}

func (a *RankedQueue) AddHighPriorityJob(job interface{}) {
	a.lock.Lock()
	defer a.lock.Unlock()
	if a.beforeAddHighPriority != nil {
		a.beforeAddHighPriority()
	}
	a.high_priority_jobs.PushFront(job)
	if a.afterAddHighPriority != nil {
		a.afterAddHighPriority()
	}
}

func (a *RankedQueue) HasNormalJob() bool {
	a.lock.Lock()
	defer a.lock.Unlock()
	return a.normal_jobs.Len() > 0 && a.normal_jobs.Front() != nil
}

func (a *RankedQueue) HasHighPriorityJob() bool {
	a.lock.Lock()
	defer a.lock.Unlock()
	return a.high_priority_jobs.Len() > 0 && a.high_priority_jobs.Front() != nil
}

func (a *RankedQueue) GetNextJob() interface{} {
	a.lock.Lock()
	defer a.lock.Unlock()

	if a.high_priority_jobs.Len() > 0 {

		return a.high_priority_jobs.Remove(a.high_priority_jobs.Front())
	}

	if a.normal_jobs.Len() > 0 {
		return a.normal_jobs.Remove(a.normal_jobs.Front())
	}

	return nil
}
