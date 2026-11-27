// =============================================================================
//  ArpgLessons - Lesson11: 仲間(ペット)のAI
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
using ArpgLessons.Lesson03;

namespace ArpgLessons.Lesson11;

/// <summary>
/// 仲間（ペット）。Character を継承し、AI（CompanionBrain）を持つ。
/// 【観察】仲間は戦って成長する？ 見た目や能力が段階的に変わる？
/// </summary>
public class Companion : Character
{
    public CompanionBrain Brain { get; } = new();

    /// <summary>成長段階（観察して必要なら使う）</summary>
    public int GrowthStage { get; private set; }

    public Companion(string name, int level, BaseStats stats)
        : base(name, level, stats)
    {
    }

    public override void TakeTurn()
    {
        // TODO: Brain.Think → Brain.DecideNextPosition で移動、Attack 状態なら攻撃
        //       （必要な情報をどこから受け取るか設計を考える）
        throw new NotImplementedException();
    }

    /// <summary>成長条件を満たしたら段階を上げる。</summary>
    public bool TryGrow()
    {
        // TODO: 条件（レベル？ 倒した数？ アイテム？）は観察から決める
        throw new NotImplementedException();
    }
}
