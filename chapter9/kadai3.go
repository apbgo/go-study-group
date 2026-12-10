package chapter9

import "sync"

// kadai3は実践編です。実務のGoコードでジェネリクスがよく使われる場面を題材に、
// これまでより少し難易度の高い課題に挑戦します。
// Q2以降はchapter5(sync)やchapter8(goroutine・チャネル)の知識も必要になります。
// データ競合を検出できるよう、テストは -race 付き(make chapter9_test)での実行がおすすめです。

// GroupBy sliceの各要素を、keyFnが返すキーでグルーピングしたmapを返却
// 同じキーのグループ内では、スライスに格納されている順番を保つこと
// ex) ユーザー一覧をチーム名でグルーピングする、といった実務の集計処理の定番
func GroupBy[T any, K comparable](slice []T, keyFn func(T) K) map[K][]T {
	// TODO Q1

	return nil
}

// Cache 任意のキーと値を扱える、goroutineセーフなインメモリキャッシュ
// 実務ではマスタデータやAPIレスポンスのキャッシュとして、このような構造をよく実装する
// キーはmapのキーにするためcomparable制約、値は何でもよいのでany制約
type Cache[K comparable, V any] struct {
	mu    sync.RWMutex
	items map[K]V
}

// NewCache Cacheのコンストラクタ
// ジェネリックな型のコンストラクタは、関数側にも型パラメータを付けて定義する
func NewCache[K comparable, V any]() *Cache[K, V] {
	// ヒント：itemsのmapをmakeで初期化しておくこと

	// TODO Q2-1

	return nil
}

// Get keyに対応する値を返却。存在しない場合はVのゼロ値とfalseを返却
func (c *Cache[K, V]) Get(key K) (V, bool) {
	// ヒント：読み取りだけなのでRLock/RUnlockを使う

	// TODO Q2-2

	var zero V
	return zero, false
}

// Set keyに対応する値をvalueで登録
func (c *Cache[K, V]) Set(key K, value V) {
	// ヒント：書き込みがあるのでLock/Unlockを使う

	// TODO Q2-3

}

// GetOrSet keyに対応する値があればそれを返却
// なければfnを呼び、その結果を登録してから返却
// 複数のgoroutineから同じkeyで同時に呼ばれても、fnの実行が1回だけになるようにすること
func (c *Cache[K, V]) GetOrSet(key K, fn func() V) V {
	// ヒント：「存在チェック」と「書き込み」の間に他のgoroutineが割り込むと
	// fnが複数回実行されてしまう。チェックから書き込みまでを1つのLockで囲むこと

	// TODO Q2-4

	var zero V
	return zero
}

// ParallelMap sliceの各要素にfnを並行に適用した結果のスライスを返却
// - 結果の順序はsliceの順序と一致させること
// - 同時に実行されるfnは最大limit個に制限すること
// 実務では、外部APIへのリクエストやDBアクセスを相手に負荷をかけすぎない範囲で
// 並行実行したい場面で、このような処理を書く
func ParallelMap[T, U any](slice []T, limit int, fn func(T) U) []U {
	// ヒント1：結果の格納先を先にmake([]U, len(slice))で確保しておけば、
	// 各goroutineはresults[i]に書き込むだけでよい(インデックスが違えば競合しない)
	// ヒント2：同時実行数の制限にはバッファ付きチャネル(セマフォ)が使える
	// ヒント3：全goroutineの完了待ちにはsync.WaitGroupを使う

	// TODO Q3 オプション

	return nil
}
