package lru

type Node struct {
	key  string
	val  any
	next *Node
	prev *Node
}

type LRUCache struct {
	mp       map[string]*Node
	capacity int
	head     *Node
	tail     *Node
}

func NewEmptyNode() *Node {
	return &Node{next: nil, prev: nil}
}

func NewNodeWithKeyandValue(key string, value any) *Node {
	return &Node{key: key, val: value, next: nil, prev: nil}
}

func NewLRUCache(capacity int) *LRUCache {
	cache := &LRUCache{
		mp:       make(map[string]*Node),
		capacity: capacity,
	}

	cache.head = NewEmptyNode()
	cache.tail = NewEmptyNode()

	cache.head.next = cache.tail
	cache.tail.prev = cache.head

	return cache
}

func (lru *LRUCache) removeNode(node *Node) {
	prevNode := node.prev
	nextNode := node.next

	prevNode.next = nextNode
	nextNode.prev = prevNode
}

func (lru *LRUCache) insertFront(node *Node) {
	firstNode := lru.head.next
	lru.head.next = node
	firstNode.prev = node
	node.prev = lru.head
	node.next = firstNode
}

func (lru *LRUCache) Get(key string) (any, bool) {
	node, ok := lru.mp[key]
	if !ok {
		return nil, false
	}

	val := node.val

	lru.removeNode(node)
	lru.insertFront(node)

	return val, true
}

func (lru *LRUCache) Delete(key string) bool {
	node, ok := lru.mp[key]

	if !ok {
		return false
	}

	lru.removeNode(node)
	delete(lru.mp, key)
	return true
}

func (lru *LRUCache) Put(key string, value any) {
	// if the value is in the map
	node, ok := lru.mp[key]

	// if key exists in map and capacity limit has not been reached
	if ok {
		node.val = value
		lru.removeNode(node)
		lru.insertFront(node)

		return
	}

	// if capacity limit has been reached
	if len(lru.mp) >= lru.capacity {
		tailNode := lru.tail.prev

		delete(lru.mp, tailNode.key)
		lru.removeNode(tailNode)
	}

	newNode := NewNodeWithKeyandValue(key, value)
	lru.mp[key] = newNode
	lru.insertFront(newNode)
}
