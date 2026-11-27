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

namespace ArpgLessons.Lesson12;

/// <summary>
/// 受けている依頼の一覧を管理する。
/// </summary>
public class QuestLog
{
    private readonly List<Quest> _quests = new();
    public IReadOnlyList<Quest> Quests => _quests;

    public void Add(Quest quest)
    {
        // TODO: 同じIDの依頼を重複して受けない
        throw new NotImplementedException();
    }

    /// <summary>モンスター撃破を、受注中の全 KillQuest に伝える。</summary>
    public void NotifyMonsterKilled(int monsterId)
    {
        // TODO: OfType<KillQuest>() を使うと便利
        throw new NotImplementedException();
    }

    /// <summary>達成済みの依頼の報酬を受け取る。</summary>
    public bool TryClaimReward(int questId, Wallet wallet, Lesson05.LevelSystem levelSystem)
    {
        // TODO: Completed のときだけ報酬を渡して Rewarded に
        throw new NotImplementedException();
    }
}
