package chapter9

// kadai2では型制約(constraint)と基底型(underlying type)を深掘りします。
//
// ■ 基底型(underlying type)とは
// type UserID int64 のように型を定義したとき、UserIDの基底型はint64です。
// UserIDとint64は「別の型」として扱われるため、int64を引数に取る関数に
// UserIDの値をそのまま渡すことはできません。
// 実務では「ただのint64」との取り違えを防ぐために、IDや金額などを
// 独自型として定義することがよくあります。
//
// ■ 型制約における ~ (チルダ)の意味
// interface{ int64 }  : int64「そのもの」だけを許可する。UserIDは渡せない
// interface{ ~int64 } : 「基底型がint64である型」を全て許可する。int64もUserIDも渡せる
//
// ■ 試してみよう
// 下のInteger制約から~を外してテストを実行すると、
// 「UserID does not satisfy Integer」のようなコンパイルエラーになります。
// ジェネリクスの型チェックは実行時ではなくコンパイル時に行われることを体感しましょう。
//
// 参考:
// https://go.dev/ref/spec#Underlying_types
// https://go.dev/ref/spec#General_interfaces

// Integer 基底型がintまたはint64である型を許可する型制約
type Integer interface {
	~int | ~int64
}

// ToInt64s sliceの各要素をint64に変換したスライスを返却
// 実務では、UserIDのような独自型のスライスをDBライブラリなどが要求する
// []int64に変換したい場面がよくある
func ToInt64s[T Integer](slice []T) []int64 {
	// ヒント：制約の型セットに含まれる全ての型がint64に変換可能なので、
	// 型パラメータTの値vもint64(v)のように型変換できる

	// TODO Q1

	return nil
}

// Join itemsを区切り文字sepで連結して返却
// 戻り値の型は引数の要素と同じTのまま返すこと
// ex) 引数:[]Path{"usr", "local", "bin"}, sep:"/" 戻り値:Path("usr/local/bin")
func Join[T ~string](items []T, sep string) T {
	// ヒント：Tの基底型はstringなので、T(sep)のようにstringからTへ型変換できる
	// また、基底型がstringである値同士は+演算子で連結できる

	// TODO Q2

	var zero T
	return zero
}

// Unique 引数のスライスから重複を除き、ユニークな値のスライスを返却
// 順序はスライスに格納されている順番のまま返却すること
// (chapter2 Q5のUniqueを任意の型で使えるようにしたジェネリクス版)
func Unique[T comparable](slice []T) []T {
	// ヒント：comparableは==と!=で比較できる型だけを許可する組み込みの型制約
	// mapのキーにできるのはcomparableな型だけなので、mapで既出かどうかを管理できる
	// フィールドが全てcomparableなstructもcomparableになる

	// TODO Q3

	return nil
}

// IDLike IDとして扱える型の制約
// 型制約には「基底型の指定」と「メソッドの要求」を同時に書くことができる
//
// TODO Q4-1
// FormatIDsの中でv.String()を呼ぼうとすると、現在の定義のままでは
// コンパイルエラーになる(制約がString()メソッドを要求していないため)
// 「基底型がint64で、かつ String() string メソッドを持つ型」だけを
// 許可する制約になるように、この定義に1行追加すること
type IDLike interface {
	~int64
}

// FormatIDs idsの各要素のString()の結果を区切り文字sepで連結して返却
// ただし重複するIDは最初の1つだけを残してスキップすること
// ex) 引数:[]UserID{1, 2, 1}, sep:"," 戻り値:"user-1,user-2"
func FormatIDs[T IDLike](ids []T, sep string) string {
	// ヒント：基底型がint64である型はcomparableでもあるので、map[T]boolのキーに使える

	// TODO Q4-2

	return ""
}
