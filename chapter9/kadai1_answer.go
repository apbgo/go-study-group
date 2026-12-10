package chapter9

// Max x, yのうち大きい方を返却
func MaxAns[T Ordered](x, y T) T {
	if x > y {
		return x
	}
	return y
}

// Map sliceの各要素に関数fnを適用した結果のスライスを返却
func MapAns[T, U any](slice []T, fn func(T) U) []U {
	result := make([]U, 0, len(slice))
	for _, v := range slice {
		result = append(result, fn(v))
	}
	return result
}

// Filter sliceの要素のうち、fnがtrueを返す要素だけを集めたスライスを返却
func FilterAns[T any](slice []T, fn func(T) bool) []T {
	var result []T
	for _, v := range slice {
		if fn(v) {
			result = append(result, v)
		}
	}
	return result
}

// Sum sliceの全要素の合計を返却
func SumAns[T Number](slice []T) T {
	var sum T
	for _, v := range slice {
		sum += v
	}
	return sum
}

// StackAns 任意の型の値を後入れ先出し(LIFO)で管理する汎用データ構造
type StackAns[T any] struct {
	items []T
}

// Push vをスタックの一番上に積む
func (s *StackAns[T]) Push(v T) {
	s.items = append(s.items, v)
}

// Pop スタックの一番上の値を取り出して返却(取り出した値はスタックから削除する)
// スタックが空の場合は、Tのゼロ値とfalseを返却
func (s *StackAns[T]) Pop() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	last := len(s.items) - 1
	v := s.items[last]
	s.items = s.items[:last]
	return v, true
}

// Reduce sliceの要素を先頭から順に畳み込んだ結果を返却
func ReduceAns[T, U any](slice []T, init U, fn func(U, T) U) U {
	acc := init
	for _, v := range slice {
		acc = fn(acc, v)
	}
	return acc
}
