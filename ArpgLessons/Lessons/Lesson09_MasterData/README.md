# Lesson09: マスターデータ(JSON)の読み込み

> シャドウフレアの動きから機能を予測し、学習用の大枠として生成した教材です（模範実装なし）。

## 観察してみよう
- モンスターやアイテムの種類の多さ → 全部コードに書くのは大変
- 図鑑の項目＝マスターデータの列になりそう

## 作るもの
`MonsterData` / `ItemData`（DTO） / `MasterDataLoader` / `MasterDataRepository`
サンプルデータ: `ArpgLessons/Data/*.json`（架空の値。ビルド時に出力フォルダへコピーされます）

## 学ぶC#
`System.Text.Json` / `record`（位置指定） / ファイル入出力 / `Path.Combine` / `Enum.TryParse` / 例外処理 `try-catch`

## 完了チェック
- [ ] JSON の全件が読み込まれ、一覧表示できる
- [ ] 存在しないIDを引いたときに分かりやすいエラーになる
- [ ] JSON を書き換えるだけでモンスターが増える

## 発展
- `MonsterData` から Lesson03 の `Monster` を生成するファクトリを作る
- ドロップ率付きのドロップテーブル
