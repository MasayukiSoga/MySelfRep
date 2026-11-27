# ArpgLessons ― C# で一からつくる ARPG 学習用プロジェクト（JetBrains Rider 用）

> **本プロジェクトについて**
> フリーゲーム「シャドウフレア (ShadowFlare)」のゲーム中の動き・挙動を観察し、
> そこから内部の機能を **予測** して、C# 学習用の **大枠（骨組み）** として生成したものです。
> - 原作のソースコード・データ・画像・音声などの素材は一切使用していません。
> - 実際の原作の内部実装とは異なります（挙動からの推測です）。
> - **機能の模範実装は含みません。** `TODO` と `NotImplementedException` の箇所を自分で実装してください。

## 開き方（Rider）
1. Rider で `ArpgLessons.sln` を開く
2. .NET 8 SDK が必要です（Rider の設定 → Toolset and Build で確認）
3. 実行（▶）するとレッスン選択メニューが出ます
4. 未実装の箇所を呼ぶと `[未実装] どこそこ` と表示されるので、そこを実装していきます

## 進め方
1. 各レッスンフォルダの `README.md` を読む
2. **「観察してみよう」** の項目を実際のゲームで観察してメモする
3. 観察結果をもとに、`TODO` を自分で実装する（計算式などに正解はありません）
4. `LessonXX.cs` の `Run()` に動作確認コードを書き、「完了チェック」を満たすまで試す

## レッスン一覧
| # | フォルダ | テーマ | 主に学ぶC# |
|---|---|---|---|
| 01 | `Lesson01_GameLoop` | ゲームループと入力 | enum, switch式, while |
| 02 | `Lesson02_Stats` | 能力値とHP/MPゲージ | プロパティ, static |
| 03 | `Lesson03_Characters` | プレイヤー/モンスター | 継承, abstract, override |
| 04 | `Lesson04_Battle` | 命中・ダメージ計算 | interface, record, event |
| 05 | `Lesson05_Level` | 経験値とレベルアップ | 配列, イベント |
| 06 | `Lesson06_Items` | アイテムと装備 | Dictionary, init, LINQ |
| 07 | `Lesson07_Inventory` | マス目型インベントリ | 二次元配列, StringBuilder |
| 08 | `Lesson08_Encyclopedia` | モンスター/アイテム図鑑 | ジェネリクス, LINQ, Func |
| 09 | `Lesson09_MasterData` | JSONマスターデータ | System.Text.Json, ファイルIO |
| 10 | `Lesson10_Map` | マップ・移動・配置 | struct, シード乱数, BFS |
| 11 | `Lesson11_Companion` | 仲間(ペット)のAI | ステートマシン |
| 12 | `Lesson12_TownShopQuest` | ショップと依頼 | 抽象クラス応用, 整合性 |
| 13 | `Lesson13_SaveLoad` | セーブ/ロード | シリアライズ, DTO |
| 14 | `Lesson14_Integration` | 総まとめ | 設計・イベント配線 |

後半のレッスンは前半のクラスを使います（例: Lesson04 は Lesson03 の `Character` を使用）。
骨組みはあくまで一例です。観察結果に合わせて、クラスや項目は自由に作り変えてください。

## 構成
```
ArpgLessons.sln
ArpgLessons/
  Program.cs          レッスン選択メニュー（起動用の土台・実装済み）
  Core/ILesson.cs     レッスン共通インターフェース（実装済み）
  Data/*.json         Lesson09 用の架空サンプルデータ
  Lessons/LessonXX_*/ 各レッスン（README.md + 骨組みの .cs）
```
