// =============================================================================
//  ArpgLessons - Lesson13: セーブとロード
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

using ArpgLessons.Lesson07;
using ArpgLessons.Lesson08;

namespace ArpgLessons.Lesson13;

/// <summary>
/// ゲーム中のオブジェクト ⇔ SaveData の変換を担当する。
/// 部品ごとにメソッドを分けて作っていきましょう。
/// </summary>
public static class SaveDataMapper
{
    public static List<SavedItem> FromInventory(GridInventory inventory)
    {
        // TODO
        throw new NotImplementedException();
    }

    public static void ApplyInventory(List<SavedItem> saved, GridInventory inventory, Lesson09.MasterDataRepository master)
    {
        // TODO: ID からマスターデータを引き、ItemInstance を作って TryPlace
        throw new NotImplementedException();
    }

    public static List<SavedEncyclopediaEntry> FromEncyclopedia(Encyclopedia<int> book)
    {
        // TODO: Lesson08 の Encyclopedia に「全エントリを列挙する」機能が必要になるはず
        throw new NotImplementedException();
    }

    public static void ApplyEncyclopedia(List<SavedEncyclopediaEntry> saved, Encyclopedia<int> book)
    {
        // TODO
        throw new NotImplementedException();
    }

    // TODO: プレイヤー・所持金・依頼 なども同様に
}
