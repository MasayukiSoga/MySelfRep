// =============================================================================
//  ArpgLessons - Lesson05: 経験値とレベルアップ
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

using ArpgLessons.Lesson02;

namespace ArpgLessons.Lesson05;

/// <summary>
/// 経験値の加算・レベルアップ・ステータスポイント振り分けを管理する。
/// </summary>
public class LevelSystem
{
    private readonly ExperienceTable _table;
    private readonly BaseStats _stats;

    public int Level { get; private set; } = 1;
    public long TotalExp { get; private set; }
    public int UnspentStatPoints { get; private set; }

    /// <summary>レベルが上がったとき (新レベル) に発生。</summary>
    public event Action<int>? LevelUp;

    public LevelSystem(ExperienceTable table, BaseStats stats)
    {
        _table = table;
        _stats = stats;
    }

    /// <summary>経験値を加算する。上がったレベル数を返す（一度に複数上がることもある）。</summary>
    public int AddExp(long amount)
    {
        // TODO:
        //  1. TotalExp に加算
        //  2. 新しいレベルを ExperienceTable で求める
        //  3. 上がった分だけ UnspentStatPoints を増やし、LevelUp イベントを発火
        //  4. 最大レベルの扱いも考える
        throw new NotImplementedException();
    }

    /// <summary>次のレベルまでの残り経験値。</summary>
    public long GetExpToNextLevel()
    {
        // TODO
        throw new NotImplementedException();
    }

    /// <summary>ポイントを1振る。ポイントが無ければ false。</summary>
    public bool AllocatePoint(StatType stat)
    {
        // TODO: switch で _stats の該当能力を +1
        throw new NotImplementedException();
    }
}
