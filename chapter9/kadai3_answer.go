package chapter9

import "sync"

// GroupBy sliceの各要素を、keyFnが返すキーでグルーピングしたmapを返却
func GroupByAns[T any, K comparable](slice []T, keyFn func(T) K) map[K][]T {
	result := make(map[K][]T)
	for _, v := range slice {
		key := keyFn(v)
		result[key] = append(result[key], v)
	}
	return result
}

// CacheAns 任意のキーと値を扱える、goroutineセーフなインメモリキャッシュ
type CacheAns[K comparable, V any] struct {
	mu    sync.RWMutex
	items map[K]V
}

// NewCacheAns CacheAnsのコンストラクタ
func NewCacheAns[K comparable, V any]() *CacheAns[K, V] {
	return &CacheAns[K, V]{
		items: make(map[K]V),
	}
}

// Get keyに対応する値を返却。存在しない場合はVのゼロ値とfalseを返却
func (c *CacheAns[K, V]) Get(key K) (V, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.items[key]
	return v, ok
}

// Set keyに対応する値をvalueで登録
func (c *CacheAns[K, V]) Set(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = value
}

// GetOrSet keyに対応する値があればそれを返却。なければfnの結果を登録してから返却
// 存在チェックから書き込みまでを1つのLockで囲むことで、fnの実行を1回だけにしている
// (この実装は別キー同士のfnも直列になる。それが問題になる規模では
// golang.org/x/sync/singleflightのような仕組みを検討する)
func (c *CacheAns[K, V]) GetOrSet(key K, fn func() V) V {
	c.mu.Lock()
	defer c.mu.Unlock()
	if v, ok := c.items[key]; ok {
		return v
	}
	v := fn()
	c.items[key] = v
	return v
}

// ParallelMap sliceの各要素にfnを並行に適用した結果のスライスを返却
func ParallelMapAns[T, U any](slice []T, limit int, fn func(T) U) []U {
	results := make([]U, len(slice))
	// バッファ付きチャネルをセマフォとして使い、同時実行数をlimitに制限する
	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup
	for i, v := range slice {
		wg.Add(1)
		// goディレクティブが1.22未満のモジュールではループ変数がgoroutine間で
		// 共有されるため、引数として渡して値を固定する
		go func(i int, v T) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			results[i] = fn(v)
		}(i, v)
	}
	wg.Wait()
	return results
}
