// =============================================================================
//  ArpgLessons - Lesson03: キャラクターと継承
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

namespace ArpgLessons.Lesson03;

/// <summary>
/// 職業。
/// 【観察】ゲーム開始時に選ぶ職業ごとに、初期能力・得意な装備・スキルが違います。
/// </summary>
public enum JobClass
{
    Warrior,
    Hunter,
    Magician,
    // TODO: 観察に合わせて調整
}

public class Player : Character
{
    public JobClass Job { get; }
    public Gauge Mp { get; protected set; }

    public Player(string name, JobClass job, BaseStats stats)
        : base(name, 1, stats)
    {
        // TODO: Job と Mp を初期化
        throw new NotImplementedException();
    }

    /// <summary>職業ごとの初期能力値を作る（ファクトリメソッド）。</summary>
    public static BaseStats CreateInitialStats(JobClass job)
    {
        // TODO: switch 式で職業ごとの初期値を返す
        throw new NotImplementedException();
    }

    public override void TakeTurn()
    {
        // TODO: 今は何もしない or メッセージ表示でOK（入力処理は後で GameLoop と繋ぐ）
        throw new NotImplementedException();
    }
}
