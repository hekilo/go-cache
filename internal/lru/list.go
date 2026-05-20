package lru

type Node struct {
	Expiration int64
	Key        string
	Value      any
	next       *Node
	prev       *Node
}

type List struct {
	head *Node
	tail *Node
	len  int
}

func NewList() *List {
	return &List{}
}

func (l *List) Len() int {
	return l.len
}

func (l *List) RemoveTail() *Node {
	if l.len == 0 {
		return nil
	}

	tail := l.tail
	l.len--
	return l.extractNode(tail)
}

func (l *List) MoveToFront(node *Node) {
	if node == l.head {
		return
	}

	l.extractNode(node)

	node.next = l.head
	node.prev = nil
	l.head.prev = node
	l.head = node
}

func (l *List) PushFront(node *Node) {
	node.prev = nil
	node.next = l.head

	if l.len != 0 {
		l.head.prev = node
	} else {
		l.tail = node
	}

	l.head = node
	l.len++
}

func (l *List) Remove(node *Node) {
	l.len--
	l.extractNode(node)
}

func (l *List) extractNode(node *Node) *Node {
	if node == l.head {
		l.head = node.next
	} else {
		node.prev.next = node.next
	}

	if node == l.tail {
		l.tail = node.prev
	} else {
		node.next.prev = node.prev
	}

	node.next, node.prev = nil, nil
	return node
}
