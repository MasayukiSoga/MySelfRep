// =============================================================================
//  ArpgLessons - Lesson12: 町 ― ショップと依頼(クエスト)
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

namespace ArpgLessons.Lesson12;

public class Lesson12 : ILesson
{
    public int Number => 12;
    public string Title => "町 ― ショップと依頼(クエスト)";

    public void Run()
    {
        // TODO:
        //  1. Wallet にお金を入れ、Shop でアイテムを買う → インベントリ表示
        //  2. お金が足りないとき／インベントリが満杯のときに失敗するか確認
        //  3. KillQuest を受注 → NotifyMonsterKilled を何回か → 達成 → 報酬受け取り
        //  4. 発展: Lesson04 の CharacterDefeated から NotifyMonsterKilled を呼ぶ
        throw new NotImplementedException();
    }
}
