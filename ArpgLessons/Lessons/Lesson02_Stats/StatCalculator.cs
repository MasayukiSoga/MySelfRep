// =============================================================================
//  ArpgLessons - Lesson02: ステータスとゲージ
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

namespace ArpgLessons.Lesson02;

/// <summary>
/// 基本能力値から「派生ステータス」（最大HP・攻撃力など）を計算する。
/// 計算式は観察から自分で予想して決めましょう（正解はありません）。
/// </summary>
public static class StatCalculator
{
    public static int CalcMaxHp(BaseStats stats, int level)
    {
        // TODO: 例) 体力とレベルから最大HPを計算する式を考える
        throw new NotImplementedException();
    }

    public static int CalcMaxMp(BaseStats stats, int level)
    {
        // TODO
        throw new NotImplementedException();
    }

    public static int CalcAttackPower(BaseStats stats)
    {
        // TODO
        throw new NotImplementedException();
    }

    public static int CalcDefense(BaseStats stats)
    {
        // TODO
        throw new NotImplementedException();
    }
}
