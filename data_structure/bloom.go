package data_structure

import (
	"math"

	"github.com/spaolacci/murmur3"
)

/*
A Bloom filter implemetation requires a N number of hashes function to hash input

Get K indices from N hashes output
--> If any of index is 0, definitely in our set (True Negative)
--> If all indices are 1, might be in the set.

Not in the set but all elements are 1 --> False Positive

		   		Predicted
			1			0
Actual	|---------|---------|
1		|    TP   |    FN  	|
--------|---------|---------|
0		|    FP   |    TN   |
*/
// TODO: concurrency, thread safety
const (
	Ln2       float64 = 0.693147180559945
	Ln2Square float64 = 0.480453013918201
	ABigSeed  uint32  = 0x9747b28c
)

type Bloom struct {
	Hashes      int
	Error       float64 // error rate
	Entries     uint64  // bloom entries capacity to maintain the error rate
	bf          []bool
	bits        uint64 // size of bloom filter in bits
	bitPerEntry float64
}

type HashOutput struct {
	a uint64
	b uint64
}

/*
- Optimal number of bits is: bits = (entries * ln(error)) / ln(2)^2
- bitPerEntry = bits/entries
- Optimal number of hash functions is: hashes = bitPerEntry * ln(2)
*/
func NewBloomFilter(entries uint64, errorRate float64) *Bloom {
	// since errorRate is < 1, ln(errorRate) < 0
	bits := -(float64(entries) * math.Log(errorRate)) / Ln2Square
	bitsPerEntry := bits / float64(entries)
	hashes := bitsPerEntry * Ln2
	uintBits := uint64(bits)
	return &Bloom{
		Hashes:      int(hashes),
		Error:       errorRate,
		Entries:     entries,
		bf:          make([]bool, uintBits),
		bits:        uint64(uintBits),
		bitPerEntry: bitsPerEntry,
	}
}

func (b *Bloom) calcHashForEntry(entry string) *HashOutput {
	hashFn := murmur3.New128WithSeed(ABigSeed)
	hashFn.Write([]byte(entry))
	x, y := hashFn.Sum128()
	return &HashOutput{
		a: x,
		b: y,
	}
}

// double hashing technique
// hash_i = a + b * i
func (b *Bloom) AddEntry(key string) {
	initHashVal := b.calcHashForEntry(key)
	for i := 0; i < b.Hashes; i++ {
		hash_i := (initHashVal.a + uint64(i)*initHashVal.b) % b.bits
		b.bf[hash_i] = true
	}
}

func (b *Bloom) CheckExist(key string) bool {
	initHashVal := b.calcHashForEntry(key)
	for i:= 0; i < b.Hashes; i++ {
		hash_i := (initHashVal.a + uint64(i)*initHashVal.b) % b.bits
		if !b.bf[hash_i] {
			return false
		}
	}
	return true
}
