package chapter9

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMax(t *testing.T) {
	t.Run("Max", func(t *testing.T) {
		// 型引数は引数から推論される(型推論)
		assert.Equal(t, 5, Max(3, 5))
		assert.Equal(t, 2.5, Max(2.5, -1.0))
		assert.Equal(t, "b", Max("a", "b"))
		// 型引数を明示的に指定することもできる
		assert.Equal(t, int64(10), Max[int64](10, 3))
	})
}

func TestMap(t *testing.T) {
	t.Run("Map", func(t *testing.T) {
		assert.Equal(t, []string{"1", "2", "3"}, Map([]int{1, 2, 3}, strconv.Itoa))
		assert.Equal(t, []int{2, 4, 6}, Map([]int{1, 2, 3}, func(i int) int { return i * 2 }))
		assert.Equal(t, []int{2, 4, 6}, Map([]string{"go", "java", "kotlin"}, func(s string) int { return len(s) }))
	})
}

func TestFilter(t *testing.T) {
	t.Run("Filter", func(t *testing.T) {
		assert.Equal(t, []int{2, 4}, Filter([]int{1, 2, 3, 4, 5}, func(i int) bool { return i%2 == 0 }))
		assert.Equal(t, []string{"go"}, Filter([]string{"go", "java", "kotlin"}, func(s string) bool { return len(s) == 2 }))
		assert.Empty(t, Filter([]int{1, 3, 5}, func(i int) bool { return i%2 == 0 }))
	})
}

func TestSum(t *testing.T) {
	t.Run("Sum", func(t *testing.T) {
		assert.Equal(t, 6, Sum([]int{1, 2, 3}))
		assert.Equal(t, 1.5, Sum([]float64{0.5, 1.0}))

		// 制約に~intと書かれているため、intを基底型とする独自型も渡すことができる
		type Yen int
		assert.Equal(t, Yen(300), Sum([]Yen{100, 200}))
	})
}

func TestStack(t *testing.T) {
	t.Run("Stack", func(t *testing.T) {
		s := &Stack[string]{}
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

		// 空の場合はゼロ値とfalse
		v, ok = s.Pop()
		assert.False(t, ok)
		assert.Equal(t, "", v)
	})
}

func TestReduce(t *testing.T) {
	t.Run("Reduce", func(t *testing.T) {
		assert.Equal(t, 6, Reduce([]int{1, 2, 3}, 0, func(acc, v int) int { return acc + v }))
		assert.Equal(t, "xab", Reduce([]string{"a", "b"}, "x", func(acc, v string) string { return acc + v }))
		// 畳み込みの入力(int)と出力(string)の型が異なる例
		assert.Equal(t, "123", Reduce([]int{1, 2, 3}, "", func(acc string, v int) string { return acc + strconv.Itoa(v) }))
	})
}
