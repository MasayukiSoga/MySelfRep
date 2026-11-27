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
/// 汎用の図鑑クラス。モンスター図鑑・アイテム図鑑の両方に使えるよう
/// ジェネリクス (TId) で作ります。
/// </summary>
public class Encyclopedia<TId> where TId : notnull
{
    private readonly Dictionary<TId, EncyclopediaEntry<TId>> _entries = new();

    /// <summary>新しく完了状態になった（＝図鑑に新登録された）ときに発生。</summary>
    public event Action<TId>? NewlyCompleted;

    /// <summary>図鑑に載る全IDを登録する（マスターデータから）。最初は全部 Unknown。</summary>
    public void RegisterAll(IEnumerable<TId> ids)
    {
        // TODO
        throw new NotImplementedException();
    }

    /// <summary>見た。Unknown → Seen にする（Completed は下げない）。</summary>
    public void MarkSeen(TId id)
    {
        // TODO
        throw new NotImplementedException();
    }

    /// <summary>倒した／入手した。Completed にして Count を増やす。初回ならイベント発火。</summary>
    public void MarkCompleted(TId id)
    {
        // TODO
        throw new NotImplementedException();
    }

    public DiscoveryState GetState(TId id)
    {
        // TODO
        throw new NotImplementedException();
    }

    /// <summary>コンプリート率 (0.0〜1.0)。</summary>
    public double GetCompletionRate()
    {
        // TODO: LINQ の Count(条件) を使う
        throw new NotImplementedException();
    }

    /// <summary>まだ埋まっていないIDの一覧（図鑑埋めの「残りリスト」）。</summary>
    public IReadOnlyList<TId> GetMissingIds()
    {
        // TODO: LINQ の Where / Select / ToList
        throw new NotImplementedException();
    }

    // TODO: 発展 — 保存用に全エントリを列挙する IEnumerable<EncyclopediaEntry<TId>> を公開（→ Lesson13）
}
