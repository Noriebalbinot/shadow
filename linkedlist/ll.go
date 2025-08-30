package ll

type LL struct {
	val  interface{}
	next *LL
}

func NewLL() *LL {
	return &LL{
		val:  nil,
		next: nil,
	}
}

type LinkedList struct {
	head *LL
	tail *LL
	len  int
}

func NewLinkedList() *LinkedList {
	return &LinkedList{
		head: nil,
		tail: nil,
		len:  0,
	}
}

func (l *LinkedList) PushBack(val interface{}) {
	newNode := NewLL()
	newNode.val = val
	if l.tail == nil {
		l.head = newNode
		l.tail = newNode
	} else {
		l.tail.next = newNode
		l.tail = newNode
	}
	l.len++
}

func (l *LinkedList) PopFront() interface{} {
	if l.head == nil {
		return nil
	}
	val := l.head.val
	l.head = l.head.next
	l.len--
	if l.head == nil {
		l.tail = nil
	}
	return val
}

func (l *LinkedList) Len() int {
	return l.len
}
