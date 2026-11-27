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

namespace ArpgLessons.Lesson05;

/// <summary>
/// レベルごとの必要経験値表。
/// 【観察】レベルが上がるほど次のレベルまでの経験値が増えていきます。
///        どんな増え方（直線？二次関数？指数？）か予想して式を作りましょう。
/// </summary>
public class ExperienceTable
{
    public int MaxLevel { get; }

    public ExperienceTable(int maxLevel)
    {
        // TODO: 必要なら配列に事前計算しておく（計算 or テーブル、どちらが良いか考える）
        throw new NotImplementedException();
    }

    /// <summary>そのレベルに到達するのに必要な「累計」経験値。</summary>
    public long GetTotalExpForLevel(int level)
    {
        // TODO
        throw new NotImplementedException();
    }

    /// <summary>累計経験値から現在レベルを求める。</summary>
    public int GetLevelForTotalExp(long totalExp)
    {
        // TODO
        throw new NotImplementedException();
    }
}
