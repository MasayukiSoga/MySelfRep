// =============================================================================
//  ArpgLessons - Lesson10: マップと移動・モンスター配置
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

namespace ArpgLessons.Lesson10;

/// <summary>
/// 1枚のマップ（町・狩り場など）。
/// </summary>
public class FieldMap
{
    public string Name { get; }
    public int Width { get; }
    public int Height { get; }
    private readonly TileType[,] _tiles;

    public FieldMap(string name, int width, int height)
    {
        // TODO: 全マス Floor で初期化（外周を Wall にするのも良い）
        throw new NotImplementedException();
    }

    public bool IsInside(Position pos)
    {
        // TODO
        throw new NotImplementedException();
    }

    public TileType GetTile(Position pos) => throw new NotImplementedException(); // TODO
    public void SetTile(Position pos, TileType type) => throw new NotImplementedException(); // TODO

    /// <summary>そのマスを歩けるか（範囲内・壁でない・水でない…）</summary>
    public bool IsWalkable(Position pos)
    {
        // TODO
        throw new NotImplementedException();
    }

    /// <summary>
    /// マップを文字で描画する。キャラクターの位置も重ねて表示できるようにする。
    /// 例: '#' 壁, '.' 床, '@' プレイヤー, 'M' モンスター
    /// </summary>
    public string Render(Position playerPos, IEnumerable<Position> monsterPositions)
    {
        // TODO: StringBuilder
        throw new NotImplementedException();
    }
}
