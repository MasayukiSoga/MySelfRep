// =============================================================================
//  ArpgLessons - Lesson03: キャラクターと継承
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

using ArpgLessons.Lesson02;

namespace ArpgLessons.Lesson03;

/// <summary>
/// モンスター。
/// 【観察】図鑑の項目（名前・レベル・経験値・落とすアイテム…）が
///        そのままモンスターが持つべきデータのヒントになります。
/// </summary>
public class Monster : Character
{
    /// <summary>図鑑番号やマスターデータと紐付けるID</summary>
    public int MonsterId { get; }
    public int ExpReward { get; }
    public int GoldReward { get; }

    public Monster(int monsterId, string name, int level, BaseStats stats, int expReward, int goldReward)
        : base(name, level, stats)
    {
        // TODO
        throw new NotImplementedException();
    }

    public override void TakeTurn()
    {
        // TODO: まずは「何もしない」or「ランダムに動く」程度でOK
        throw new NotImplementedException();
    }

    // TODO: TakeDamage を override して、HPが0になったら「倒れた」メッセージを出してみよう
}
