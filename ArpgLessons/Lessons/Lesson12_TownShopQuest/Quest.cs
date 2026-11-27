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

/// <summary>依頼の進行状態。</summary>
public enum QuestState
{
    NotStarted,
    Active,
    Completed,  // 条件達成（報告待ち）
    Rewarded,   // 報酬受け取り済み
}

/// <summary>
/// 依頼（クエスト）の基底クラス。
/// 【観察】町で受ける依頼の種類（○○を何体倒せ／○○を持ってこい …）を書き出して、
///        派生クラスとして作ってみましょう。
/// </summary>
public abstract class Quest
{
    public int Id { get; }
    public string Title { get; }
    public QuestState State { get; protected set; } = QuestState.NotStarted;
    public long RewardGold { get; }
    public long RewardExp { get; }

    protected Quest(int id, string title, long rewardGold, long rewardExp)
    {
        // TODO
        throw new NotImplementedException();
    }

    public void Accept()
    {
        // TODO: NotStarted のときだけ Active に
        throw new NotImplementedException();
    }

    /// <summary>進行状況の表示用文字列（例: "3 / 10"）</summary>
    public abstract string GetProgressText();
}

/// <summary>「モンスターを○体倒せ」型の依頼。</summary>
public class KillQuest : Quest
{
    public int TargetMonsterId { get; }
    public int RequiredCount { get; }
    public int CurrentCount { get; private set; }

    public KillQuest(int id, string title, int targetMonsterId, int requiredCount, long rewardGold, long rewardExp)
        : base(id, title, rewardGold, rewardExp)
    {
        // TODO
        throw new NotImplementedException();
    }

    /// <summary>モンスターを倒したときに呼ぶ。対象なら数を進め、達成で Completed に。</summary>
    public void OnMonsterKilled(int monsterId)
    {
        // TODO
        throw new NotImplementedException();
    }

    public override string GetProgressText() => throw new NotImplementedException(); // TODO
}

// TODO: 発展 — CollectQuest（アイテムを集める）などを自分で追加
