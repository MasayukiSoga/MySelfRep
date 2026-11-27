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

namespace ArpgLessons.Lesson08;

/// <summary>
/// 図鑑の表示を担当する（データと表示を分ける練習）。
/// 名前は外から関数で受け取るので、モンスターにもアイテムにも使えます。
/// </summary>
public static class EncyclopediaView
{
    /// <summary>
    /// 図鑑を一覧表示する。
    /// </summary>
    /// <param name="book">表示する図鑑</param>
    /// <param name="ids">表示順に並んだID</param>
    /// <param name="getName">ID から名前を得る関数</param>
    public static void Print<TId>(Encyclopedia<TId> book, IEnumerable<TId> ids, Func<TId, string> getName)
        where TId : notnull
    {
        // TODO:
        //  - Unknown なら "???"、Seen なら名前だけ、Completed なら名前と討伐数 など
        //  - 最後にコンプリート率を "%" で表示
        throw new NotImplementedException();
    }
}
