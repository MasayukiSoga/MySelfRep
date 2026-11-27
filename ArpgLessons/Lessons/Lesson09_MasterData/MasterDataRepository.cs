// =============================================================================
//  ArpgLessons - Lesson09: マスターデータ(JSON)の読み込み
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

namespace ArpgLessons.Lesson09;

/// <summary>
/// 読み込んだマスターデータを ID で素早く引けるように保持する。
/// </summary>
public class MasterDataRepository
{
    private readonly Dictionary<int, MonsterData> _monsters = new();
    private readonly Dictionary<int, ItemDefinition> _items = new();

    public IEnumerable<int> AllMonsterIds => _monsters.Keys;
    public IEnumerable<int> AllItemIds => _items.Keys;

    /// <summary>Data フォルダから全部読み込む。</summary>
    public void LoadAll(string dataDirectory)
    {
        // TODO: Path.Combine(dataDirectory, "monsters.json") など
        //       ID が重複していたら？ 気付けるようにしておくと後で助かる
        throw new NotImplementedException();
    }

    public MonsterData GetMonster(int id)
    {
        // TODO: 見つからなければ KeyNotFoundException など
        throw new NotImplementedException();
    }

    public ItemDefinition GetItem(int id)
    {
        // TODO
        throw new NotImplementedException();
    }
}
