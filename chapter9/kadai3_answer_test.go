package chapter9

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGroupByAns(t *testing.T) {
	t.Run("GroupByAns", func(t *testing.T) {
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
		}, GroupByAns(users, func(u user) string { return u.Team }))

		assert.Equal(t, map[int][]string{
			2: {"go"},
			4: {"java", "ruby"},
		}, GroupByAns([]string{"go", "java", "ruby"}, func(s string) int { return len(s) }))
	})
}

func TestCacheAns(t *testing.T) {
	t.Run("GetとSet", func(t *testing.T) {
		c := NewCacheAns[string, int]()

		_, ok := c.Get("a")
		assert.False(t, ok)

		c.Set("a", 100)
		v, ok := c.Get("a")
		assert.True(t, ok)
		assert.Equal(t, 100, v)
	})

	t.Run("GetOrSet", func(t *testing.T) {
		c := NewCacheAns[string, string]()
		var calls int32

		v := c.GetOrSet("key", func() string {
			atomic.AddInt32(&calls, 1)
			return "value"
		})
		assert.Equal(t, "value", v)

		v = c.GetOrSet("key", func() string {
			atomic.AddInt32(&calls, 1)
			return "other"
		})
		assert.Equal(t, "value", v)
		assert.Equal(t, int32(1), atomic.LoadInt32(&calls))
	})

	t.Run("GetOrSetは並行に呼ばれてもfnを1回しか実行しない", func(t *testing.T) {
		c := NewCacheAns[string, int]()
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

func TestParallelMapAns(t *testing.T) {
	t.Run("ParallelMapAns", func(t *testing.T) {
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
		got := ParallelMapAns([]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, 5, fn)
		elapsed := time.Since(start)

		assert.Equal(t, []int{0, 2, 4, 6, 8, 10, 12, 14, 16, 18}, got)
		assert.LessOrEqual(t, peak, 5)
		assert.Less(t, elapsed.Milliseconds(), int64(150))
	})
}
