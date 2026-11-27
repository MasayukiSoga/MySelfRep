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
/// JSON ファイルからマスターデータを読み込む。
/// データをコードに直書きせず、外部ファイルにする理由を考えながら作りましょう。
/// </summary>
public static class MasterDataLoader
{
    public static IReadOnlyList<MonsterData> LoadMonsters(string path)
    {
        // TODO:
        //  - File.ReadAllText でファイルを読む
        //  - System.Text.Json.JsonSerializer.Deserialize<List<MonsterData>> で変換
        //  - JsonSerializerOptions { PropertyNameCaseInsensitive = true } が必要になるはず
        //  - ファイルが無い／壊れているときはどうする？
        throw new NotImplementedException();
    }

    public static IReadOnlyList<ItemData> LoadItems(string path)
    {
        // TODO
        throw new NotImplementedException();
    }

    /// <summary>DTO → ゲーム内で使う ItemDefinition への変換。</summary>
    public static ItemDefinition ToDefinition(ItemData data)
    {
        // TODO: Type 文字列は Enum.Parse / Enum.TryParse で ItemType に変換
        throw new NotImplementedException();
    }
}
