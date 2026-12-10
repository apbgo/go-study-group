package chapter9

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMaxAns(t *testing.T) {
	t.Run("MaxAns", func(t *testing.T) {
		assert.Equal(t, 5, MaxAns(3, 5))
		assert.Equal(t, 2.5, MaxAns(2.5, -1.0))
		assert.Equal(t, "b", MaxAns("a", "b"))
		assert.Equal(t, int64(10), MaxAns[int64](10, 3))
	})
}

func TestMapAns(t *testing.T) {
	t.Run("MapAns", func(t *testing.T) {
		assert.Equal(t, []string{"1", "2", "3"}, MapAns([]int{1, 2, 3}, strconv.Itoa))
		assert.Equal(t, []int{2, 4, 6}, MapAns([]int{1, 2, 3}, func(i int) int { return i * 2 }))
		assert.Equal(t, []int{2, 4, 6}, MapAns([]string{"go", "java", "kotlin"}, func(s string) int { return len(s) }))
	})
}

func TestFilterAns(t *testing.T) {
	t.Run("FilterAns", func(t *testing.T) {
		assert.Equal(t, []int{2, 4}, FilterAns([]int{1, 2, 3, 4, 5}, func(i int) bool { return i%2 == 0 }))
		assert.Equal(t, []string{"go"}, FilterAns([]string{"go", "java", "kotlin"}, func(s string) bool { return len(s) == 2 }))
		assert.Empty(t, FilterAns([]int{1, 3, 5}, func(i int) bool { return i%2 == 0 }))
	})
}

func TestSumAns(t *testing.T) {
	t.Run("SumAns", func(t *testing.T) {
		assert.Equal(t, 6, SumAns([]int{1, 2, 3}))
		assert.Equal(t, 1.5, SumAns([]float64{0.5, 1.0}))

		type Yen int
		assert.Equal(t, Yen(300), SumAns([]Yen{100, 200}))
	})
}

func TestStackAns(t *testing.T) {
	t.Run("StackAns", func(t *testing.T) {
		s := &StackAns[string]{}
		s.Push("a")
		s.Push("b")
		s.Push("c")

		v, ok := s.Pop()
		assert.True(t, ok)
		assert.Equal(t, "c", v)

		v, ok = s.Pop()
		assert.True(t, ok)
		assert.Equal(t, "b", v)

		v, ok = s.Pop()
		assert.True(t, ok)
		assert.Equal(t, "a", v)

		v, ok = s.Pop()
		assert.False(t, ok)
		assert.Equal(t, "", v)
	})
}

func TestReduceAns(t *testing.T) {
	t.Run("ReduceAns", func(t *testing.T) {
		assert.Equal(t, 6, ReduceAns([]int{1, 2, 3}, 0, func(acc, v int) int { return acc + v }))
		assert.Equal(t, "xab", ReduceAns([]string{"a", "b"}, "x", func(acc, v string) string { return acc + v }))
		assert.Equal(t, "123", ReduceAns([]int{1, 2, 3}, "", func(acc string, v int) string { return acc + strconv.Itoa(v) }))
	})
}
