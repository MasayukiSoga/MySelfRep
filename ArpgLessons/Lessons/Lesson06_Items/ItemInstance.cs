// =============================================================================
//  ArpgLessons - Lesson06: アイテムと装備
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

namespace ArpgLessons.Lesson06;

/// <summary>
/// 実際に「持っている1個（1スタック）」のアイテム。
/// 同じ種類でも、個数や（発展）ランダムな追加効果は個体ごとに違う。
/// ItemDefinition（種類）と ItemInstance（個体）を分ける設計を学びます。
/// </summary>
public class ItemInstance
{
    public ItemDefinition Definition { get; }
    public int Quantity { get; private set; }

    public ItemInstance(ItemDefinition definition, int quantity = 1)
    {
        // TODO: quantity が MaxStack を超えたら？ 0以下なら？
        throw new NotImplementedException();
    }

    /// <summary>同じ種類なら重ねる。重ねきれなかった余りの個数を返す。</summary>
    public int TryStack(ItemInstance other)
    {
        // TODO
        throw new NotImplementedException();
    }

    /// <summary>個数を減らす（ポーションを使う等）。0 になったら呼び出し側で削除する。</summary>
    public void Consume(int amount)
    {
        // TODO
        throw new NotImplementedException();
    }

    // TODO: 発展 — ランダムな追加効果（例: 攻撃力+3）のリストを持たせる
}
