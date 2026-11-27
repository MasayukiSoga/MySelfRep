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

/// <summary>図鑑の1項目の「記録」部分（プレイヤーごとに変わる情報）。</summary>
public class EncyclopediaEntry<TId> where TId : notnull
{
    public TId Id { get; }
    public DiscoveryState State { get; set; }

    /// <summary>倒した数／入手した数</summary>
    public int Count { get; set; }

    /// <summary>初めて完了状態になった日時（発展: 表示に使う）</summary>
    public DateTime? FirstCompletedAt { get; set; }

    public EncyclopediaEntry(TId id)
    {
        Id = id;
    }
}
