package chapter9

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToInt64sAns(t *testing.T) {
	t.Run("ToInt64sAns", func(t *testing.T) {
		assert.Equal(t, []int64{1, 2, 3}, ToInt64sAns([]UserID{1, 2, 3}))
		assert.Equal(t, []int64{10, 20}, ToInt64sAns([]int{10, 20}))
		assert.Equal(t, []int64{30}, ToInt64sAns([]int64{30}))
	})
}

func TestJoinAns(t *testing.T) {
	t.Run("JoinAns", func(t *testing.T) {
		type Path string
		assert.Equal(t, Path("usr/local/bin"), JoinAns([]Path{"usr", "local", "bin"}, "/"))
		assert.Equal(t, "a-b-c", JoinAns([]string{"a", "b", "c"}, "-"))
		assert.Equal(t, Path(""), JoinAns([]Path{}, "/"))
	})
}

func TestUniqueAns(t *testing.T) {
	t.Run("UniqueAns", func(t *testing.T) {
		assert.Equal(t, []int{21, 4, 5}, UniqueAns([]int{21, 21, 4, 5}))
		assert.Equal(t, []string{"go", "java"}, UniqueAns([]string{"go", "java", "go"}))

		type point struct{ X, Y int }
		assert.Equal(t, []point{{1, 2}, {3, 4}}, UniqueAns([]point{{1, 2}, {3, 4}, {1, 2}}))
	})
}

func TestFormatIDsAns(t *testing.T) {
	t.Run("FormatIDsAns", func(t *testing.T) {
		assert.Equal(t, "user-1,user-2,user-3", FormatIDsAns([]UserID{1, 2, 1, 3}, ","))
		assert.Equal(t, "user-5", FormatIDsAns([]UserID{5, 5, 5}, " / "))
		assert.Equal(t, "", FormatIDsAns([]UserID{}, ","))
	})
}
