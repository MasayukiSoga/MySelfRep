// =============================================================================
//  ArpgLessons - Lesson04: 戦闘とダメージ計算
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

using ArpgLessons.Lesson03;

namespace ArpgLessons.Lesson04;

/// <summary>
/// 命中判定・ダメージ計算。計算式は観察から自分で予想して作りましょう。
/// </summary>
public class DamageCalculator
{
    private readonly IRandomProvider _random;

    public DamageCalculator(IRandomProvider random)
    {
        _random = random;
    }

    /// <summary>命中率 (0.0〜1.0) を計算する。器用さ・レベル差などを考慮？</summary>
    public double CalcHitRate(Character attacker, Character defender)
    {
        // TODO
        throw new NotImplementedException();
    }

    /// <summary>攻撃1回分の結果を計算する（まだHPは減らさない）。</summary>
    public AttackResult Calculate(Character attacker, Character defender)
    {
        // TODO:
        //  1. 命中判定（_random.NextDouble() < 命中率）
        //  2. 基本ダメージ = 攻撃力 - 防御力 など（最低1にする？）
        //  3. ダメージのブレ（乱数で ±○%）
        //  4. クリティカル判定
        throw new NotImplementedException();
    }
}
