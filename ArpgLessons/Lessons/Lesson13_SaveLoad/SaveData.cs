// =============================================================================
//  ArpgLessons - Lesson13: セーブとロード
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

namespace ArpgLessons.Lesson13;

/// <summary>
/// セーブファイルに書き出す内容（DTO）。
/// ゲーム中のクラスをそのまま保存せず、保存専用の形に変換するのがポイント。
/// 【観察】ロードしたときに何が元通りになっているか（位置？ 図鑑？ 依頼の進行？）
/// </summary>
public class SaveData
{
    public int Version { get; set; } = 1;
    public DateTime SavedAt { get; set; }

    public string PlayerName { get; set; } = "";
    public string Job { get; set; } = "";
    public int Level { get; set; }
    public long TotalExp { get; set; }
    public long Gold { get; set; }

    public List<SavedItem> Inventory { get; set; } = new();
    public List<SavedEncyclopediaEntry> MonsterBook { get; set; } = new();
    public List<SavedQuest> Quests { get; set; } = new();

    // TODO: 能力値、装備、現在のマップと位置、仲間の状態 など
}

public class SavedItem
{
    public int ItemId { get; set; }
    public int Quantity { get; set; }
    public int X { get; set; }
    public int Y { get; set; }
}

public class SavedEncyclopediaEntry
{
    public int Id { get; set; }
    public string State { get; set; } = "";
    public int Count { get; set; }
}

public class SavedQuest
{
    public int QuestId { get; set; }
    public string State { get; set; } = "";
    public int Progress { get; set; }
}
