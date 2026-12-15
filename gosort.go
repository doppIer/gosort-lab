// Sukru Bedirhan Hocuk 251ADB011
// Resources used: Tour of Go (https://go.dev/tour), Go standard library docs (https://pkg.go.dev/std), AI: Claude (Claude Code, Anthropic) - https://claude.ai/code/cshk_01Cv7FE2unL41ouXbUFeoyJ8Qv9CAd1DbJGfYtGUbhhVpg

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "SukruBedirhan"
	StudentSurname = "Hocuk"
	StudentID      = "251ADB011"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
//
// AI (Claude): prompts "give me a structure for this task", "do the step 0",
// then continued to the next step; Claude wrote this function.
// k grows until k*k >= n, which is ceil(sqrt(n)) without floating point.
func ChunkCount(n int) int {
	k := 0
	for k*k < n {
		k++
	}
	if k < 4 {
		k = 4
	}
	return k
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
//
// AI (Claude): prompts "tuitorme to write the code" and
// "how do I split n items into k groups so sizes differ by at most 1".
// Claude explained base = n/k and extra = n%k, with the first extra chunks
// getting one more item; Claude checked the loop with the tests.
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	size := len(nums) / k
	extra := len(nums) % k
	start := 0
	for i := 0; i < k; i++ {
		end := start + size
		if i < extra {
			end++
		}
		chunks[i] = nums[start:end]
		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
//
// AI (Claude): prompt "tuitorme to write the code"; Claude explained the
// two-index merge and pointed out the missing "return result" at the end.
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
//
// AI (Claude): prompt "now tutor me for MergeAll"; Claude explained merging
// the chunks one at a time into a running result with MergeTwo.
func MergeAll(chunks [][]int) []int {
	result := []int{}
	for _, c := range chunks {
		result = MergeTwo(result, c)
	}
	return result
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
//
// AI (Claude): prompts "lets push at the end" (next step) and
// "explain why wg.Add must come before go"; Claude explained sync.WaitGroup:
// Add before go, defer Done inside the goroutine, Wait after the loop.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, c := range chunks {
		wg.Add(1)
		go func(chunk []int) {
			defer wg.Done()
			sortFn(chunk)
		}(c)
	}
	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
//
// AI (Claude): prompts "lets continue with the next task" and
// "explain why sub-slices share memory with nums"; Claude explained that
// sub-slices share the underlying array, so nums is copied before splitting.
func ConcurrentSort(nums []int) []int {
	numsCopy := make([]int, len(nums))
	copy(numsCopy, nums)
	chunks := SplitChunks(numsCopy, ChunkCount(len(numsCopy)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
//
// AI (Claude): prompt "How do I split a string by newlines in go"; Claude
// explained strings.Split + TrimSpace and pointed out the missing
// strconv.Atoi line.
func ParseNumbers(text string) ([]int, error) {
	nums := []int{}
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
