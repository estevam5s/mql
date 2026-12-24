package index

import (
	"bytes"
	"fmt"
	"sync"
)

type BTreeIndex struct {
	root       *btreeNode
	degree     int
	mu         sync.RWMutex
	unique     bool
	field      string
	collection string
}

type btreeNode struct {
	keys     [][]byte
	values   []interface{}
	children []*btreeNode
	leaf     bool
	n        int
}

func NewBTreeIndex(degree int, field, collection string, unique bool) *BTreeIndex {
	return &BTreeIndex{
		degree:     degree,
		root:       newBTreeNode(degree, true),
		unique:     unique,
		field:      field,
		collection: collection,
	}
}

func newBTreeNode(degree int, leaf bool) *btreeNode {
	return &btreeNode{
		keys:     make([][]byte, 2*degree-1),
		values:   make([]interface{}, 2*degree-1),
		children: make([]*btreeNode, 2*degree),
		leaf:     leaf,
		n:        0,
	}
}

func (idx *BTreeIndex) Insert(key []byte, value interface{}) error {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	if idx.unique {
		if _, found := idx.Search(key); found {
			return fmt.Errorf("chave duplicada: %s", string(key))
		}
	}

	if idx.root.n == 2*idx.degree-1 {
		newRoot := newBTreeNode(idx.degree, false)
		oldRoot := idx.root
		idx.root = newRoot
		newRoot.children[0] = oldRoot
		idx.splitChild(newRoot, 0)
		idx.insertNonFull(newRoot, key, value)
	} else {
		idx.insertNonFull(idx.root, key, value)
	}

	return nil
}

func (idx *BTreeIndex) splitChild(parent *btreeNode, i int) {
	child := parent.children[i]
	newChild := newBTreeNode(idx.degree, child.leaf)
	newChild.n = idx.degree - 1

	for j := 0; j < idx.degree-1; j++ {
		newChild.keys[j] = child.keys[j+idx.degree]
		newChild.values[j] = child.values[j+idx.degree]
	}

	if !child.leaf {
		for j := 0; j < idx.degree; j++ {
			newChild.children[j] = child.children[j+idx.degree]
		}
	}

	child.n = idx.degree - 1

	for j := parent.n; j > i; j-- {
		parent.children[j+1] = parent.children[j]
	}
	parent.children[i+1] = newChild

	for j := parent.n - 1; j >= i; j-- {
		parent.keys[j+1] = parent.keys[j]
		parent.values[j+1] = parent.values[j]
	}
	parent.keys[i] = child.keys[idx.degree-1]
	parent.values[i] = child.values[idx.degree-1]

	parent.n++
}

func (idx *BTreeIndex) insertNonFull(node *btreeNode, key []byte, value interface{}) {
	i := node.n - 1

	if node.leaf {
		for i >= 0 && bytes.Compare(key, node.keys[i]) < 0 {
			node.keys[i+1] = node.keys[i]
			node.values[i+1] = node.values[i]
			i--
		}
		node.keys[i+1] = make([]byte, len(key))
		copy(node.keys[i+1], key)
		node.values[i+1] = value
		node.n++
	} else {
		for i >= 0 && bytes.Compare(key, node.keys[i]) < 0 {
			i--
		}
		i++

		if node.children[i].n == 2*idx.degree-1 {
			idx.splitChild(node, i)
			if bytes.Compare(key, node.keys[i]) > 0 {
				i++
			}
		}
		idx.insertNonFull(node.children[i], key, value)
	}
}

func (idx *BTreeIndex) Search(key []byte) (interface{}, bool) {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	return idx.searchRecursive(idx.root, key)
}

func (idx *BTreeIndex) searchRecursive(node *btreeNode, key []byte) (interface{}, bool) {
	i := 0
	for i < node.n && bytes.Compare(key, node.keys[i]) > 0 {
		i++
	}

	if i < node.n && bytes.Equal(key, node.keys[i]) {
		return node.values[i], true
	}

	if node.leaf {
		return nil, false
	}

	return idx.searchRecursive(node.children[i], key)
}

func (idx *BTreeIndex) Delete(key []byte) error {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	if _, found := idx.Search(key); !found {
		return fmt.Errorf("chave não encontrada: %s", string(key))
	}

	idx.deleteRecursive(idx.root, key)
	return nil
}

func (idx *BTreeIndex) deleteRecursive(node *btreeNode, key []byte) {
	i := 0
	for i < node.n && bytes.Compare(key, node.keys[i]) > 0 {
		i++
	}

	if i < node.n && bytes.Equal(key, node.keys[i]) {
		if node.leaf {
			idx.removeFromLeaf(node, i)
		} else {
			idx.deleteFromInternal(node, i)
		}
	} else {
		if node.leaf {
			return
		}

		flag := false
		if i == node.n {
			flag = true
		} else {
			flag = node.children[i].n < idx.degree
		}

		if node.children[i].n < idx.degree {
			idx.fillChild(node, i)
		}

		if flag && i > node.n {
			idx.deleteRecursive(node.children[i-1], key)
		} else {
			idx.deleteRecursive(node.children[i], key)
		}
	}
}

func (idx *BTreeIndex) removeFromLeaf(node *btreeNode, i int) {
	for j := i; j < node.n-1; j++ {
		node.keys[j] = node.keys[j+1]
		node.values[j] = node.values[j+1]
	}
	node.n--
}

func (idx *BTreeIndex) deleteFromInternal(node *btreeNode, i int) {
	key := node.keys[i]

	if node.children[i].n >= idx.degree {
		predKey, predValue := idx.getPredecessor(node.children[i])
		node.keys[i] = predKey
		node.values[i] = predValue
		idx.deleteRecursive(node.children[i], predKey)
	} else if node.children[i+1].n >= idx.degree {
		succKey, succValue := idx.getSuccessor(node.children[i+1])
		node.keys[i] = succKey
		node.values[i] = succValue
		idx.deleteRecursive(node.children[i+1], succKey)
	} else {
		idx.mergeChildren(node, i)
		idx.deleteRecursive(node.children[i], key)
	}
}

func (idx *BTreeIndex) getPredecessor(node *btreeNode) (key []byte, value interface{}) {
	current := node
	for !current.leaf {
		current = current.children[current.n]
	}
	return current.keys[current.n-1], current.values[current.n-1]
}

func (idx *BTreeIndex) getSuccessor(node *btreeNode) (key []byte, value interface{}) {
	current := node
	for !current.leaf {
		current = current.children[0]
	}
	return current.keys[0], current.values[0]
}

func (idx *BTreeIndex) fillChild(node *btreeNode, i int) {
	if i != 0 && node.children[i-1].n >= idx.degree {
		idx.borrowFromPrev(node, i)
	} else if i != node.n && node.children[i+1].n >= idx.degree {
		idx.borrowFromNext(node, i)
	} else {
		if i != node.n {
			idx.mergeChildren(node, i)
		} else {
			idx.mergeChildren(node, i-1)
		}
	}
}

func (idx *BTreeIndex) borrowFromPrev(node *btreeNode, i int) {
	child := node.children[i]
	sibling := node.children[i-1]

	for j := child.n; j > 0; j-- {
		child.keys[j] = child.keys[j-1]
		child.values[j] = child.values[j-1]
	}

	if !child.leaf {
		for j := child.n; j > 0; j-- {
			child.children[j] = child.children[j-1]
		}
	}

	child.keys[0] = node.keys[i-1]
	child.values[0] = node.values[i-1]

	if !child.leaf {
		child.children[0] = sibling.children[sibling.n]
	}

	node.keys[i-1] = sibling.keys[sibling.n-1]
	node.values[i-1] = sibling.values[sibling.n-1]

	child.n++
	sibling.n--
}

func (idx *BTreeIndex) borrowFromNext(node *btreeNode, i int) {
	child := node.children[i]
	sibling := node.children[i+1]

	child.keys[child.n] = node.keys[i]
	child.values[child.n] = node.values[i]

	if !child.leaf {
		child.children[child.n+1] = sibling.children[0]
	}

	node.keys[i] = sibling.keys[0]
	node.values[i] = sibling.values[0]

	for j := 0; j < sibling.n-1; j++ {
		sibling.keys[j] = sibling.keys[j+1]
		sibling.values[j] = sibling.values[j+1]
	}

	if !sibling.leaf {
		for j := 0; j < sibling.n; j++ {
			sibling.children[j] = sibling.children[j+1]
		}
	}

	child.n++
	sibling.n--
}

func (idx *BTreeIndex) mergeChildren(node *btreeNode, i int) {
	child := node.children[i]
	sibling := node.children[i+1]

	child.keys[idx.degree-1] = node.keys[i]
	child.values[idx.degree-1] = node.values[i]

	for j := 0; j < sibling.n; j++ {
		child.keys[j+idx.degree] = sibling.keys[j]
		child.values[j+idx.degree] = sibling.values[j]
	}

	if !child.leaf {
		for j := 0; j <= sibling.n; j++ {
			child.children[j+idx.degree] = sibling.children[j]
		}
	}

	for j := i; j < node.n-1; j++ {
		node.keys[j] = node.keys[j+1]
		node.values[j] = node.values[j+1]
		node.children[j+1] = node.children[j+2]
	}

	child.n += sibling.n + 1
	node.n--

	sibling = nil
}

func (idx *BTreeIndex) RangeScan(startKey, endKey []byte) []interface{} {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	var results []interface{}
	idx.rangeScanRecursive(idx.root, startKey, endKey, &results)
	return results
}

func (idx *BTreeIndex) rangeScanRecursive(node *btreeNode, startKey, endKey []byte, results *[]interface{}) {
	i := 0
	for i < node.n {
		if !node.leaf {
			idx.rangeScanRecursive(node.children[i], startKey, endKey, results)
		}

		if bytes.Compare(node.keys[i], startKey) >= 0 && bytes.Compare(node.keys[i], endKey) <= 0 {
			*results = append(*results, node.values[i])
		}

		i++
	}

	if !node.leaf {
		idx.rangeScanRecursive(node.children[i], startKey, endKey, results)
	}
}

func (idx *BTreeIndex) Count() int {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	return idx.countRecursive(idx.root)
}

func (idx *BTreeIndex) countRecursive(node *btreeNode) int {
	count := node.n

	if !node.leaf {
		for i := 0; i <= node.n; i++ {
			count += idx.countRecursive(node.children[i])
		}
	}

	return count
}

func (idx *BTreeIndex) GetStats() map[string]interface{} {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	return map[string]interface{}{
		"field":       idx.field,
		"collection":  idx.collection,
		"unique":      idx.unique,
		"total_keys":  idx.Count(),
		"degree":      idx.degree,
	}
}

var _ = fmt.Sprintf
