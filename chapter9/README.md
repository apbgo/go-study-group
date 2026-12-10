# chapter9 ジェネリクス(型パラメータ)

Go 1.18で追加されたジェネリクスを学びます。

## 必要な環境
ジェネリクスを使うため、Go 1.18以上が必要です。
```
go version
```
で1.18未満の場合はGoをアップデートしてください。

## 課題の構成
難易度順に3つのファイルに分かれています。
- `kadai1.go` : ジェネリクスの基本(型パラメータ、型制約、ジェネリックなデータ構造)
- `kadai2.go` : 型制約の深掘り(基底型と`~`、`comparable`、メソッドを要求する制約)
- `kadai3.go` : 実践編(グルーピング、goroutineセーフなキャッシュ、並行Map) ※難易度高め

## 課題の進め方
これまでのchapterと同様に、各kadaiファイルの`TODO`部分を実装して、テストが通るようにしてください。

リポジトリ全体のgo.modは古いGo(1.13)のままなので、chapter9は独立したGo Moduleになっています。
テストはリポジトリルートから以下で実行してください(kadai3はデータ競合を検出できる-race付きがおすすめです)。
```
make chapter9_test
```
もしくは
```
cd chapter9 && go test -v -race ./...
```

## 学ぶこと
- 型パラメータの基本構文 `func F[T any](v T)`
- 型制約(constraint)の定義とユニオン型 `interface { ~int | ~string }`
- `~`(チルダ)による基底型(underlying type)の指定と、独自型(`type UserID int64`)の扱い
- 「基底型の指定」と「メソッドの要求」を組み合わせた型制約
- 組み込みの型制約 `any` / `comparable`
- ジェネリックなデータ構造 `type Stack[T any] struct` とそのコンストラクタ
- ゼロ値を返すイディオム `var zero T`
- 型パラメータの値の型変換 `int64(v)` / `T(s)`
- 実務での応用(GroupBy、キャッシュ、同時実行数を制限した並行処理)

## 参考
- https://go.dev/doc/tutorial/generics
- https://go.dev/blog/intro-generics
- https://go.dev/ref/spec#Type_parameter_declarations
- https://go.dev/ref/spec#Underlying_types
