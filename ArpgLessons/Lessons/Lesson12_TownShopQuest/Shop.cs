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

using ArpgLessons.Lesson06;
using ArpgLessons.Lesson07;

namespace ArpgLessons.Lesson12;

/// <summary>
/// 町のお店。
/// 【観察】売値は買値の何割？ 品揃えは固定？ 時間・レベルで変わる？
/// </summary>
public class Shop
{
    public string Name { get; }
    private readonly List<ItemDefinition> _stock = new();
    public IReadOnlyList<ItemDefinition> Stock => _stock;

    /// <summary>売却時の買い取り率（例: 0.5 なら半額）</summary>
    public double SellRate { get; init; } = 0.5;

    public Shop(string name, IEnumerable<ItemDefinition> stock)
    {
        // TODO
        throw new NotImplementedException();
    }

    /// <summary>
    /// 購入。お金が足りない・インベントリに入らないなら失敗。
    /// 「お金だけ減ってアイテムが入らない」ことが起きない順番を考えよう。
    /// </summary>
    public bool TryBuy(ItemDefinition item, Wallet wallet, GridInventory inventory)
    {
        // TODO
        throw new NotImplementedException();
    }

    /// <summary>売却。インベントリから取り除いてお金を得る。得た金額を返す。</summary>
    public long Sell(int x, int y, Wallet wallet, GridInventory inventory)
    {
        // TODO
        throw new NotImplementedException();
    }
}
