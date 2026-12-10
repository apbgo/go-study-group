package chapter9

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

// UserID 実務でよくある「ただのint64と区別するための独自型」
// 基底型はint64
type UserID int64

// String fmt.Stringerの実装
func (u UserID) String() string {
	return fmt.Sprintf("user-%d", int64(u))
}

func TestToInt64s(t *testing.T) {
	t.Run("ToInt64s", func(t *testing.T) {
		// 制約が~int64なので、独自型UserIDのスライスを渡せる
		assert.Equal(t, []int64{1, 2, 3}, ToInt64s([]UserID{1, 2, 3}))
		// もちろんintやint64そのもののスライスも渡せる
		assert.Equal(t, []int64{10, 20}, ToInt64s([]int{10, 20}))
		assert.Equal(t, []int64{30}, ToInt64s([]int64{30}))
	})
}

func TestJoin(t *testing.T) {
	t.Run("Join", func(t *testing.T) {
		type Path string
		// 戻り値がstringではなくPath型のままであることに注目
		assert.Equal(t, Path("usr/local/bin"), Join([]Path{"usr", "local", "bin"}, "/"))
		assert.Equal(t, "a-b-c", Join([]string{"a", "b", "c"}, "-"))
		assert.Equal(t, Path(""), Join([]Path{}, "/"))
	})
}

func TestUnique(t *testing.T) {
	t.Run("Unique", func(t *testing.T) {
		assert.Equal(t, []int{21, 4, 5}, Unique([]int{21, 21, 4, 5}))
		assert.Equal(t, []string{"go", "java"}, Unique([]string{"go", "java", "go"}))

		// フィールドが全てcomparableなstructはcomparableなので渡せる
		type point struct{ X, Y int }
		assert.Equal(t, []point{{1, 2}, {3, 4}}, Unique([]point{{1, 2}, {3, 4}, {1, 2}}))
	})
}

func TestFormatIDs(t *testing.T) {
	t.Run("FormatIDs", func(t *testing.T) {
		assert.Equal(t, "user-1,user-2,user-3", FormatIDs([]UserID{1, 2, 1, 3}, ","))
		assert.Equal(t, "user-5", FormatIDs([]UserID{5, 5, 5}, " / "))
		assert.Equal(t, "", FormatIDs([]UserID{}, ","))
	})
}
