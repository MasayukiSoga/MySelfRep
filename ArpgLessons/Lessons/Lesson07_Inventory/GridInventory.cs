// =============================================================================
//  ArpgLessons - Lesson07: グリッド型インベントリ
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

namespace ArpgLessons.Lesson07;

/// <summary>
/// マス目（グリッド）型のインベントリ。
/// 【観察】アイテムごとに縦横のサイズがあり、空いているマスにしか置けません。
///        大きな武器は場所を取り、パズルのように整理する必要があります。
/// </summary>
public class GridInventory
{
    public int Width { get; }
    public int Height { get; }

    /// <summary>各マスにどのアイテムが置かれているか（null なら空き）。</summary>
    private readonly PlacedItem?[,] _cells;
    private readonly List<PlacedItem> _items = new();

    public IReadOnlyList<PlacedItem> Items => _items;

    public GridInventory(int width, int height)
    {
        // TODO
        throw new NotImplementedException();
    }

    /// <summary>(x, y) を左上としてそのアイテムが置けるか。</summary>
    public bool CanPlace(ItemInstance item, int x, int y)
    {
        // TODO:
        //  1. はみ出さないか（x + 幅 <= Width など）
        //  2. 範囲内のマスが全部空いているか（二重ループ）
        throw new NotImplementedException();
    }

    /// <summary>指定位置に置く。置けたら true。</summary>
    public bool TryPlace(ItemInstance item, int x, int y)
    {
        // TODO: CanPlace → _cells を埋める → _items に追加
        throw new NotImplementedException();
    }

    /// <summary>空いている場所を自動で探して置く（拾ったとき用）。</summary>
    public bool TryAutoPlace(ItemInstance item)
    {
        // TODO: 左上から順に CanPlace を試す。先に「重ねられる同種アイテム」を探すと親切。
        throw new NotImplementedException();
    }

    /// <summary>(x, y) のマスにあるアイテムを取り出す（そのアイテムが占める全マスを空ける）。</summary>
    public ItemInstance? RemoveAt(int x, int y)
    {
        // TODO
        throw new NotImplementedException();
    }

    /// <summary>デバッグ表示用。空きは '.'、アイテムは頭文字などで表示する。</summary>
    public string ToDebugString()
    {
        // TODO: StringBuilder を使うと良い
        throw new NotImplementedException();
    }
}
