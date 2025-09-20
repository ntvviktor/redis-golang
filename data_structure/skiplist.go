package data_structure

import (
	"math/rand"
	"strings"
	"time"
)

const (
	// Maximum level of the skiplist (2^32 elements)
	MaxLevel = 32
	// Probability for level generation
	P = 0.5
)

// SkiplistLevel represents a single level in a skiplist node
type SkiplistLevel struct {
	forward *SkiplistNode
	span    uint64 // Number of nodes between current node and forward node at this level
}

type SkiplistNode struct {
	member   string  // The element/member (like Redis ZADD member)
	score    float64 // The score for sorting
	backward *SkiplistNode
	levels   []SkiplistLevel
}

// Skiplist represents the skiplist data structure
type Skiplist struct {
	head   *SkiplistNode
	tail   *SkiplistNode
	length uint64
	level  int
	rand   *rand.Rand
}

// NewSkiplist creates and initializes a new skiplist
func NewSkiplist() *Skiplist {
	sl := &Skiplist{
		length: 0,
		level:  1,
		rand:   rand.New(rand.NewSource(time.Now().UnixNano())),
	}
	
	// Create header node with max levels
	sl.head = sl.createNode(MaxLevel, 0, "")
	for i := 0; i < MaxLevel; i++ {
		sl.head.levels[i].forward = nil
		sl.head.levels[i].span = 0
	}
	sl.head.backward = nil
	sl.tail = nil
	
	return sl
}

// createNode creates a new skiplist node
func (sl *Skiplist) createNode(level int, score float64, member string) *SkiplistNode {
	node := &SkiplistNode{
		member:   member,
		score:    score,
		backward: nil,
		levels:   make([]SkiplistLevel, level),
	}
	return node
}

// randomLevel generates a random level for a new node
func (sl *Skiplist) randomLevel() int {
	level := 1
	for sl.rand.Float64() < P && level < MaxLevel {
		level++
	}
	return level
}

// compareNode compares two nodes for ordering
// Returns true if n1 should come before n2
func compareNodes(score1 float64, member1 string, score2 float64, member2 string) bool {
	if score1 != score2 {
		return score1 < score2
	}
	return strings.Compare(member1, member2) < 0
}

// Insert adds a new node with given score and member to the skiplist
func (sl *Skiplist) Insert(score float64, member string) *SkiplistNode {
	update := make([]*SkiplistNode, MaxLevel)
	rank := make([]uint64, MaxLevel)
	
	x := sl.head
	
	// Find insertion position and calculate ranks
	for i := sl.level - 1; i >= 0; i-- {
		// Inherit rank from level above
		if i == sl.level-1 {
			rank[i] = 0
		} else {
			rank[i] = rank[i+1]
		}
		
		// Move forward while next node should come before new node
		for x.levels[i].forward != nil &&
			compareNodes(x.levels[i].forward.score, x.levels[i].forward.member, score, member) {
			rank[i] += x.levels[i].span
			x = x.levels[i].forward
		}
		update[i] = x
	}
	
	// Check if node already exists (optional - depends on your requirements)
	// You can uncomment this to prevent duplicates
	// if x.levels[0].forward != nil && 
	//    x.levels[0].forward.score == score && 
	//    x.levels[0].forward.member == member {
	//     return x.levels[0].forward
	// }
	
	// Generate random level for new node
	level := sl.randomLevel()
	
	// Update skiplist level if necessary
	if level > sl.level {
		for i := sl.level; i < level; i++ {
			rank[i] = 0
			update[i] = sl.head
			update[i].levels[i].span = sl.length
		}
		sl.level = level
	}
	
	// Create new node
	x = sl.createNode(level, score, member)
	
	// Insert node and update spans
	for i := 0; i < level; i++ {
		x.levels[i].forward = update[i].levels[i].forward
		update[i].levels[i].forward = x
		
		// Update spans
		x.levels[i].span = update[i].levels[i].span - (rank[0] - rank[i])
		update[i].levels[i].span = (rank[0] - rank[i]) + 1
	}
	
	// Increment span for untouched levels
	for i := level; i < sl.level; i++ {
		update[i].levels[i].span++
	}
	
	// Update backward pointer
	if update[0] == sl.head {
		x.backward = nil
	} else {
		x.backward = update[0]
	}
	
	// Update backward pointer of next node
	if x.levels[0].forward != nil {
		x.levels[0].forward.backward = x
	} else {
		sl.tail = x
	}
	
	sl.length++
	return x
}

// Delete removes a node with given score and member from the skiplist
func (sl *Skiplist) Delete(score float64, member string) bool {
	update := make([]*SkiplistNode, MaxLevel)
	x := sl.head
	
	// Find the node to delete
	for i := sl.level - 1; i >= 0; i-- {
		for x.levels[i].forward != nil &&
			compareNodes(x.levels[i].forward.score, x.levels[i].forward.member, score, member) {
			x = x.levels[i].forward
		}
		update[i] = x
	}
	
	// Check if the node exists
	x = x.levels[0].forward
	if x != nil && x.score == score && x.member == member {
		sl.deleteNode(x, update)
		return true
	}
	
	return false
}

// deleteNode is an internal method to delete a node
func (sl *Skiplist) deleteNode(x *SkiplistNode, update []*SkiplistNode) {
	// Update forward pointers and spans
	for i := 0; i < sl.level; i++ {
		if update[i].levels[i].forward == x {
			update[i].levels[i].span += x.levels[i].span - 1
			update[i].levels[i].forward = x.levels[i].forward
		} else {
			update[i].levels[i].span--
		}
	}
	
	// Update backward pointer
	if x.levels[0].forward != nil {
		x.levels[0].forward.backward = x.backward
	} else {
		sl.tail = x.backward
	}
	
	// Update skiplist level
	for sl.level > 1 && sl.head.levels[sl.level-1].forward == nil {
		sl.level--
	}
	
	sl.length--
}

// Search checks if a node with given score and member exists
func (sl *Skiplist) Search(score float64, member string) bool {
	x := sl.head
	
	for i := sl.level - 1; i >= 0; i-- {
		for x.levels[i].forward != nil &&
			compareNodes(x.levels[i].forward.score, x.levels[i].forward.member, score, member) {
			x = x.levels[i].forward
		}
	}
	
	x = x.levels[0].forward
	return x != nil && x.score == score && x.member == member
}

// GetRank returns the rank of a node with given score and member
// Returns 0 if the node doesn't exist, otherwise returns 1-based rank
func (sl *Skiplist) GetRank(score float64, member string) uint64 {
	var rank uint64 = 0
	x := sl.head
	
	for i := sl.level - 1; i >= 0; i-- {
		for x.levels[i].forward != nil &&
			(x.levels[i].forward.score < score ||
				(x.levels[i].forward.score == score &&
					strings.Compare(x.levels[i].forward.member, member) <= 0)) {
			rank += x.levels[i].span
			x = x.levels[i].forward
		}
		
		// Check if we found the node
		if x.member == member && x.score == score {
			return rank
		}
	}
	
	return 0 // Node not found
}

// GetNodeByRank returns the node at the given rank (1-based)
func (sl *Skiplist) GetNodeByRank(rank uint64) *SkiplistNode {
	if rank == 0 || rank > sl.length {
		return nil
	}
	
	var traversed uint64 = 0
	x := sl.head
	
	for i := sl.level - 1; i >= 0; i-- {
		for x.levels[i].forward != nil && traversed+x.levels[i].span <= rank {
			traversed += x.levels[i].span
			x = x.levels[i].forward
		}
		if traversed == rank {
			return x
		}
	}
	
	return nil
}

// UpdateScore updates the score of an existing member
func (sl *Skiplist) UpdateScore(member string, oldScore float64, newScore float64) *SkiplistNode {
	// First, find and verify the node exists
	update := make([]*SkiplistNode, MaxLevel)
	x := sl.head
	
	// Find the node with oldScore and member
	for i := sl.level - 1; i >= 0; i-- {
		for x.levels[i].forward != nil &&
			compareNodes(x.levels[i].forward.score, x.levels[i].forward.member, oldScore, member) {
			x = x.levels[i].forward
		}
		update[i] = x
	}
	
	x = x.levels[0].forward
	
	// Verify the node exists
	if x == nil || x.score != oldScore || x.member != member {
		return nil // Node not found
	}
	
	// Check if we can update in-place (score doesn't break ordering)
	if (x.backward == nil || x.backward.score < newScore) &&
		(x.levels[0].forward == nil || x.levels[0].forward.score > newScore) {
		x.score = newScore
		return x
	}
	
	// Need to reinsert: delete and insert with new score
	sl.deleteNode(x, update)
	return sl.Insert(newScore, member)
}

// GetRange returns nodes in the given rank range (inclusive, 1-based)
func (sl *Skiplist) GetRange(start, stop uint64) []*SkiplistNode {
	if start > stop || start == 0 || start > sl.length {
		return nil
	}
	
	if stop > sl.length {
		stop = sl.length
	}
	
	result := make([]*SkiplistNode, 0, stop-start+1)
	
	// Find starting node
	x := sl.GetNodeByRank(start)
	if x == nil {
		return nil
	}
	
	// Collect nodes in range
	for i := start; i <= stop && x != nil; i++ {
		result = append(result, x)
		x = x.levels[0].forward
	}
	
	return result
}

// GetRangeByScore returns nodes with scores in the given range
func (sl *Skiplist) GetRangeByScore(minScore, maxScore float64, offset, limit int) []*SkiplistNode {
	x := sl.head
	
	// Find first node with score >= minScore
	for i := sl.level - 1; i >= 0; i-- {
		for x.levels[i].forward != nil && x.levels[i].forward.score < minScore {
			x = x.levels[i].forward
		}
	}
	
	x = x.levels[0].forward
	
	// Skip offset nodes
	for offset > 0 && x != nil {
		x = x.levels[0].forward
		offset--
	}
	
	// Collect nodes up to limit
	result := make([]*SkiplistNode, 0)
	count := 0
	
	for x != nil && x.score <= maxScore && (limit == 0 || count < limit) {
		result = append(result, x)
		x = x.levels[0].forward
		count++
	}
	
	return result
}

// Length returns the number of nodes in the skiplist
func (sl *Skiplist) Length() uint64 {
	return sl.length
}

// Clear removes all nodes from the skiplist
func (sl *Skiplist) Clear() {
	x := sl.head.levels[0].forward
	
	for x != nil {
		next := x.levels[0].forward
		x = next
	}
	
	// Reset header
	for i := 0; i < MaxLevel; i++ {
		sl.head.levels[i].forward = nil
		sl.head.levels[i].span = 0
	}
	
	sl.tail = nil
	sl.length = 0
	sl.level = 1
}

// ToSlice returns all nodes as a slice (ordered by score)
func (sl *Skiplist) ToSlice() []*SkiplistNode {
	result := make([]*SkiplistNode, 0, sl.length)
	x := sl.head.levels[0].forward
	
	for x != nil {
		result = append(result, x)
		x = x.levels[0].forward
	}
	
	return result
}

func ExampleUsage() {
	sl := NewSkiplist()
	
	sl.Insert(10.5, "apple")
	sl.Insert(20.3, "banana")
	sl.Insert(15.7, "cherry")
	sl.Insert(20.3, "date") 
	
	rank := sl.GetRank(15.7, "cherry")
	println("Rank of cherry:", rank)
	sl.UpdateScore("apple", 10.5, 25.0)
	
	nodes := sl.GetRange(1, 3)
	for _, node := range nodes {
		println(node.member, node.score)
	}
	
	nodesByScore := sl.GetRangeByScore(15.0, 25.0, 0, 10)
	for _, node := range nodesByScore {
		println(node.member, node.score)
	}
}