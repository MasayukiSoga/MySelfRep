# Lesson03: キャラクターと継承

> シャドウフレアの動きから機能を予測し、学習用の大枠として生成した教材です（模範実装なし）。

## 観察してみよう
- プレイヤーとモンスターの「共通点」と「違い」を書き出す
- 職業ごとの初期ステータスの違い

## 作るもの
`Character`（抽象基底） / `Player` / `Monster` / `JobClass`

## 学ぶC#
`abstract` / `virtual` / `override` / `protected` / `base(...)` / ポリモーフィズム / `List<T>`

## 完了チェック
- [ ] `List<Character>` に Player と Monster を混ぜて同じ処理で回せる
- [ ] Monster のHPを0にすると `IsAlive == false`

## 発展
- 「仲間（ペット）」も Character の派生にできるか考える（→ Lesson11）
