package chapter9

// chapter9ではGo 1.18で追加されたジェネリクス(型パラメータ)を学びます。
// 関数名や型名の直後に [T any] のように書くことで、型をパラメータとして受け取ることができます。
// 参考:
// https://go.dev/doc/tutorial/generics
// https://go.dev/blog/intro-generics

// Ordered 大小比較(<, >など)ができる型だけを許可する型制約(constraint)
// インタフェースに型のユニオン(|)を書くことで、型制約として使用できる
// ~int のように ~ を付けると「intを基底型(underlying type)とする独自型」も許可される
type Ordered interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64 | ~string
}

// Max x, yのうち大きい方を返却
// 型パラメータTにはOrdered制約を満たす任意の型が渡ってくる
func Max[T Ordered](x, y T) T {
	// ヒント：制約がOrderedなので、Tの値同士は x > y のように比較できる

	// TODO Q1

	var zero T
	return zero
}

// Map sliceの各要素に関数fnを適用した結果のスライスを返却
// ex) Map([]int{1, 2, 3}, strconv.Itoa) 戻り値:[]string{"1", "2", "3"}
func Map[T, U any](slice []T, fn func(T) U) []U {
	// ヒント：anyはinterface{}のエイリアスで、型制約としては「任意の型」を意味する
	// 入力の型Tと出力の型Uが異なっていてもよいことに注目

	// TODO Q2

	return nil
}

// Filter sliceの要素のうち、fnがtrueを返す要素だけを集めたスライスを返却
// 順序はスライスに格納されている順番のまま返却すること
// ex) 引数:[]int{1, 2, 3, 4}, 偶数判定のfn 戻り値:[]int{2, 4}
func Filter[T any](slice []T, fn func(T) bool) []T {
	// TODO Q3

	return nil
}

// Number 数値型だけを許可する型制約
type Number interface {
	~int | ~int32 | ~int64 | ~float32 | ~float64
}

// Sum sliceの全要素の合計を返却
func Sum[T Number](slice []T) T {
	// ヒント：制約Numberを満たす型は数値型のみなので、Tの値同士は+演算子で加算できる

	// TODO Q4

	var zero T
	return zero
}

// Stack 任意の型の値を後入れ先出し(LIFO)で管理する汎用データ構造
// 型パラメータは関数だけでなくstructにも定義できる
type Stack[T any] struct {
	items []T
}

// Push vをスタックの一番上に積む
func (s *Stack[T]) Push(v T) {
	// TODO Q5-1

}

// Pop スタックの一番上の値を取り出して返却(取り出した値はスタックから削除すること)
// スタックが空の場合は、Tのゼロ値とfalseを返却
func (s *Stack[T]) Pop() (T, bool) {
	// ヒント：ジェネリクスでは nil や 0 を直接返せないため、
	// var zero T のように宣言してゼロ値を返すイディオムがよく使われる

	// TODO Q5-2

	var zero T
	return zero, false
}

// Reduce sliceの要素を先頭から順に畳み込んだ結果を返却
// accの初期値はinitとし、各要素vに対して acc = fn(acc, v) を繰り返した最終的なaccを返却
// ex) 引数:[]int{1, 2, 3}, init:0, fn:accとvの和 戻り値:6
// ex) 引数:[]string{"a", "b"}, init:"x", fn:accとvの連結 戻り値:"xab"
func Reduce[T, U any](slice []T, init U, fn func(U, T) U) U {
	// TODO Q6 オプション

	var zero U
	return zero
}
