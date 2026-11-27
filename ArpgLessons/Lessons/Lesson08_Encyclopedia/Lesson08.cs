// =============================================================================
//  ArpgLessons - Lesson08: 図鑑システム
// -----------------------------------------------------------------------------
//  【このファイルについて】
//  本プロジェクトは、フリーゲーム「シャドウフレア (ShadowFlare)」の
//  ゲーム中の動き・挙動を観察し、そこから内部の機能を「予測」して、
//  C# 学習用の大枠（骨組み）として生成したものです。
//
//  ・原作のソースコード／データ／画像・音声などの素材は一切使用していません。
//  ・実際の原作の内部実装とは異なります（あくまで挙動からの推測です）。
//  ・機能の実装（模範解答）は含めていません。
//    TODO と NotImplementedException の箇所を、自分の手で一から実装してください。
// =============================================================================

using ArpgLessons.Core;

namespace ArpgLessons.Lesson08;

public class Lesson08 : ILesson
{
    public int Number => 8;
    public string Title => "図鑑システム (モンスター/アイテム)";

    public void Run()
    {
        // TODO:
        //  1. Encyclopedia<int> をモンスター図鑑として作り、ID 1〜10 を RegisterAll
        //  2. NewlyCompleted に「図鑑に登録されました！」の表示を登録
        //  3. いくつか MarkSeen / MarkCompleted して EncyclopediaView.Print で表示
        //  4. GetMissingIds で「あと何が足りないか」を表示
        //  5. 発展: Lesson04 の CharacterDefeated から MarkCompleted を呼ぶ
        throw new NotImplementedException();
    }
}
