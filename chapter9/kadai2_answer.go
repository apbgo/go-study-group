package chapter9

import "strings"

// ToInt64s sliceの各要素をint64に変換したスライスを返却
func ToInt64sAns[T Integer](slice []T) []int64 {
	result := make([]int64, 0, len(slice))
	for _, v := range slice {
		result = append(result, int64(v))
	}
	return result
}

// Join itemsを区切り文字sepで連結して返却。戻り値の型は引数の要素と同じTのまま
func JoinAns[T ~string](items []T, sep string) T {
	var result T
	for i, item := range items {
		if i != 0 {
			result += T(sep)
		}
		result += item
	}
	return result
}

// Unique 引数のスライスから重複を除き、ユニークな値のスライスを返却
func UniqueAns[T comparable](slice []T) []T {
	seen := make(map[T]bool, len(slice))
	var result []T
	for _, v := range slice {
		if seen[v] {
			continue
		}
		seen[v] = true
		result = append(result, v)
	}
	return result
}

// IDLikeAns Q4-1の答え
// 基底型の指定(~int64)とメソッドの要求(String() string)を両方満たす型だけを許可する
type IDLikeAns interface {
	~int64
	String() string
}

// FormatIDs idsの各要素のString()の結果を区切り文字sepで連結して返却(重複はスキップ)
func FormatIDsAns[T IDLikeAns](ids []T, sep string) string {
	seen := make(map[T]bool, len(ids))
	var sb strings.Builder
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		if sb.Len() > 0 {
			sb.WriteString(sep)
		}
		sb.WriteString(id.String())
	}
	return sb.String()
}
