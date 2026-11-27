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
/// 装備中のアイテムを管理する。
/// </summary>
public class Equipment
{
    private readonly Dictionary<EquipSlot, ItemInstance> _equipped = new();

    /// <summary>装備変更時に発生（ステータス再計算のきっかけ）。</summary>
    public event Action? Changed;

    public ItemInstance? GetItem(EquipSlot slot)
    {
        // TODO: TryGetValue を使う
        throw new NotImplementedException();
    }

    /// <summary>
    /// 装備する。元々付けていたアイテムを返す（無ければ null）。
    /// 装備できないスロットなら例外 or false など、方針を自分で決める。
    /// </summary>
    public ItemInstance? Equip(EquipSlot slot, ItemInstance item, int playerLevel)
    {
        // TODO:
        //  1. item.Definition.GetEquippableSlots() に slot が含まれるか
        //  2. 必要レベルを満たすか
        //  3. 両手武器なら盾を外す…なども観察して考える
        throw new NotImplementedException();
    }

    public ItemInstance? Unequip(EquipSlot slot)
    {
        // TODO
        throw new NotImplementedException();
    }

    public int GetTotalAttackBonus()
    {
        // TODO: LINQ の Sum を使うとすっきり書ける
        throw new NotImplementedException();
    }

    public int GetTotalDefenseBonus()
    {
        // TODO
        throw new NotImplementedException();
    }
}
