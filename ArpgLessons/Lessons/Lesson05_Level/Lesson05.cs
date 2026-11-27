// =============================================================================
//  ArpgLessons - Lesson05: 経験値とレベルアップ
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

namespace ArpgLessons.Lesson05;

public class Lesson05 : ILesson
{
    public int Number => 5;
    public string Title => "経験値とレベルアップ";

    public void Run()
    {
        // TODO:
        //  1. ExperienceTable の Lv1〜20 の必要経験値を一覧表示して、増え方を確認
        //  2. LevelSystem に LevelUp イベントを登録し、AddExp を何度か呼ぶ
        //  3. 大量の経験値で一気に複数レベル上がるか確認
        //  4. AllocatePoint でポイントを振り、BaseStats が変わるか確認
        throw new NotImplementedException();
    }
}
