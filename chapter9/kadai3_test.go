package chapter9

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGroupBy(t *testing.T) {
	t.Run("GroupBy", func(t *testing.T) {
		type user struct {
			Name string
			Team string
		}
		users := []user{
			{Name: "sato", Team: "red"},
			{Name: "suzuki", Team: "blue"},
			{Name: "takahashi", Team: "red"},
		}
		assert.Equal(t, map[string][]user{
			"red":  {{Name: "sato", Team: "red"}, {Name: "takahashi", Team: "red"}},
			"blue": {{Name: "suzuki", Team: "blue"}},
		}, GroupBy(users, func(u user) string { return u.Team }))

		// キーの型はcomparableであれば何でもよい
		assert.Equal(t, map[int][]string{
			2: {"go"},
			4: {"java", "ruby"},
		}, GroupBy([]string{"go", "java", "ruby"}, func(s string) int { return len(s) }))
	})
}

func TestCache(t *testing.T) {
	t.Run("GetとSet", func(t *testing.T) {
		c := NewCache[string, int]()

		_, ok := c.Get("a")
		assert.False(t, ok)

		c.Set("a", 100)
		v, ok := c.Get("a")
		assert.True(t, ok)
		assert.Equal(t, 100, v)
	})

	t.Run("GetOrSet", func(t *testing.T) {
		c := NewCache[string, string]()
		var calls int32

		v := c.GetOrSet("key", func() string {
			atomic.AddInt32(&calls, 1)
			return "value"
		})
		assert.Equal(t, "value", v)

		// 2回目はキャッシュから返されるのでfnは呼ばれない
		v = c.GetOrSet("key", func() string {
			atomic.AddInt32(&calls, 1)
			return "other"
		})
		assert.Equal(t, "value", v)
		assert.Equal(t, int32(1), atomic.LoadInt32(&calls))
	})

	t.Run("GetOrSetは並行に呼ばれてもfnを1回しか実行しない", func(t *testing.T) {
		c := NewCache[string, int]()
		var calls int32
		var wg sync.WaitGroup

		for i := 0; i < 50; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				v := c.GetOrSet("key", func() int {
					atomic.AddInt32(&calls, 1)
					time.Sleep(time.Millisecond)
					return 42
				})
				assert.Equal(t, 42, v)
			}()
		}
		wg.Wait()
		assert.Equal(t, int32(1), atomic.LoadInt32(&calls))
	})
}

func TestParallelMap(t *testing.T) {
	t.Run("ParallelMap", func(t *testing.T) {
		// fnが同時にいくつ実行されているかを記録する
		var mu sync.Mutex
		current, peak := 0, 0

		fn := func(i int) int {
			mu.Lock()
			current++
			if current > peak {
				peak = current
			}
			mu.Unlock()

			time.Sleep(20 * time.Millisecond)

			mu.Lock()
			current--
			mu.Unlock()
			return i * 2
		}

		start := time.Now()
		got := ParallelMap([]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, 5, fn)
		elapsed := time.Since(start)

		// 結果は入力の順序を保つこと
		assert.Equal(t, []int{0, 2, 4, 6, 8, 10, 12, 14, 16, 18}, got)
		// 同時実行数はlimit以下に制限されていること
		assert.LessOrEqual(t, peak, 5)
		// 並行実行されていること(逐次実行だと20ms×10=200ms以上かかる)
		assert.Less(t, elapsed.Milliseconds(), int64(150))
	})
}
