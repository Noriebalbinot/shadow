package queue

func (a *RankedQueue) setBeforeAddHighPriority(fn func()) {
	a.beforeAddHighPriority = fn
}

func (a *RankedQueue) setAfterAddHighPriority(fn func()) {
	a.afterAddHighPriority = fn
}

func (a *RankedQueue) setBeforeAddNormal(fn func()) {
	a.beforeAddNormal = fn
}

func (a *RankedQueue) setAfterAddNormal(fn func()) {
	a.afterAddNormal = fn
}
