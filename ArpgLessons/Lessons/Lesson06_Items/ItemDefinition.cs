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
/// アイテムの「種類としての情報」（マスターデータ）。全ての同名アイテムで共通。
/// 例: 「ショートソード」という種類は攻撃力○、サイズ1x3、値段○ … 
/// 【観察】アイテム図鑑に載っている項目がヒント。
/// </summary>
public class ItemDefinition
{
    public int Id { get; init; }
    public string Name { get; init; } = "";
    public ItemType Type { get; init; }

    /// <summary>インベントリ上の横幅（マス数）— Lesson07 で使用</summary>
    public int Width { get; init; } = 1;
    /// <summary>インベントリ上の縦幅（マス数）— Lesson07 で使用</summary>
    public int Height { get; init; } = 1;

    public int Price { get; init; }
    public int RequiredLevel { get; init; }
    public int MaxStack { get; init; } = 1;

    public int Attack { get; init; }
    public int Defense { get; init; }

    // TODO: 必要な項目を追加（必要能力値、耐久度、効果量 など）

    /// <summary>このアイテムをどのスロットに装備できるか。</summary>
    public IReadOnlyList<EquipSlot> GetEquippableSlots()
    {
        // TODO: Type から装備可能スロットを返す（指輪 → Ring1/Ring2 など）。装備品でなければ空。
        throw new NotImplementedException();
    }
}
