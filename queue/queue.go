package queue

import (
	"sync"

	ll "shadow/linkedlist"
)

type RankedQueue struct {
	normal_jobs           ll.LinkedList
	high_priority_jobs    ll.LinkedList
	beforeAddHighPriority func()
	afterAddHighPriority  func()
	beforeAddNormal       func()
	afterAddNormal        func()
	lock                  sync.Mutex
}

func NewRankedQueue() *RankedQueue {
	return &RankedQueue{
		normal_jobs:           *ll.NewLinkedList(),
		high_priority_jobs:    *ll.NewLinkedList(),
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
	a.normal_jobs.PushBack(job)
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
	a.high_priority_jobs.PushBack(job)
	if a.afterAddHighPriority != nil {
		a.afterAddHighPriority()
	}
}

func (a *RankedQueue) HasNormalJob() bool {
	a.lock.Lock()
	defer a.lock.Unlock()
	return a.normal_jobs.Len() > 0
}

func (a *RankedQueue) HasHighPriorityJob() bool {
	a.lock.Lock()
	defer a.lock.Unlock()
	return a.high_priority_jobs.Len() > 0
}

func (a *RankedQueue) GetNextJob() interface{} {
	a.lock.Lock()
	defer a.lock.Unlock()

	if a.high_priority_jobs.Len() > 0 {
		return a.high_priority_jobs.PopFront()
	}

	if a.normal_jobs.Len() > 0 {
		return a.normal_jobs.PopFront()
	}

	return nil
}
