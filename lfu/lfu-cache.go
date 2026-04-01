package lfu

import "math"

type Node struct {
	key  string
	val  any
	freq int
	next *Node
	prev *Node
}

type List struct {
	head *Node
	tail *Node
}

type LFUCache struct {
	mpp      map[string]*Node
	list     map[int]*List
	capacity int
	minFreq  int
}

func NewEmptyNode() *Node {
	return &Node{next: nil, prev: nil}
}

func NewNodeWithKeyandValue(key string, val any) *Node {
	return &Node{key: key, val: val, freq: 1, next: nil, prev: nil}
}

func NewList() *List {
	list := &List{}

	list.head = NewEmptyNode()
	list.tail = NewEmptyNode()

	list.head.next = list.tail
	list.tail.prev = list.head

	return list
}

func NewLFUCache(cap int) *LFUCache {
	lfuCache := &LFUCache{
		capacity: cap,
		mpp:      make(map[string]*Node),
		list:     map[int]*List{},
	}

	return lfuCache
}

func (list *List) removeNode(node *Node) {
	prevNode := node.prev
	nextNode := node.next

	prevNode.next = nextNode
	nextNode.prev = prevNode
}

func (list *List) insertFront(node *Node) {
	mainNode := list.head.next
	list.head.next = node
	mainNode.prev = node
	node.prev = list.head
	node.next = mainNode
}

func (list *List) isEmpty() bool {
	return list.head.next == list.tail
}

func (lfu *LFUCache) updateFreq(node *Node) {
	nodeList, ok := lfu.list[node.freq]

	if ok {
		nodeList.removeNode(node)

		if nodeList.isEmpty() {
			delete(lfu.list, node.freq)

			if lfu.minFreq == node.freq {
				lfu.minFreq = node.freq + 1
			}
		}
	}

	node.freq = node.freq + 1
	targetList, found := lfu.list[node.freq]

	if found {
		targetList.insertFront(node)
	} else {
		newEmptyList := NewList()
		newEmptyList.insertFront(node)

		lfu.list[node.freq] = newEmptyList
	}
}

func (lfu *LFUCache) Get(key string) (any, bool) {
	node, ok := lfu.mpp[key]

	if !ok {
		return nil, false
	}

	lfu.updateFreq(node)
	return node.val, true
}

func (lfu *LFUCache) Delete(key string) bool {
	node, ok := lfu.mpp[key]

	if !ok {
		return false
	}

	targetList := lfu.list[node.freq]
	delete(lfu.mpp, key)
	targetList.removeNode(node)

	if targetList.isEmpty() {
		delete(lfu.list, node.freq)
		if node.freq == lfu.minFreq {
			minFreq := math.MaxInt32
			for key := range lfu.list {
				if key < minFreq {
					minFreq = key
				}
			}

			if minFreq != math.MaxInt32 {
				lfu.minFreq = minFreq
			}
		}
	}
	return true
}

func (lfu *LFUCache) Put(key string, val any) {
	node, ok := lfu.mpp[key]
	if ok {
		node.val = val
		lfu.updateFreq(node)
		return
	}

	if len(lfu.mpp) >= lfu.capacity {
		targetList := lfu.list[lfu.minFreq]

		targetNode := targetList.tail.prev

		targetList.removeNode(targetNode)
		delete(lfu.mpp, targetNode.key)

		if targetList.isEmpty() {
			delete(lfu.list, targetNode.freq)
		}
	}

	newNode := NewNodeWithKeyandValue(key, val)
	lfu.mpp[newNode.key] = newNode
	targetList, found := lfu.list[newNode.freq]

	if found {
		targetList.insertFront(newNode)

		if newNode.freq < lfu.minFreq {
			lfu.minFreq = newNode.freq
		}
	} else {
		newList := NewList()
		newList.insertFront(newNode)
		lfu.list[newNode.freq] = newList

		lfu.minFreq = newNode.freq
	}
}
