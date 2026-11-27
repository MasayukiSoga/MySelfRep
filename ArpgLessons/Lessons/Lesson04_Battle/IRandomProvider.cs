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

namespace ArpgLessons.Lesson04;

/// <summary>
/// 乱数の取得を抽象化する。
/// テストや検証のとき「必ず命中」「必ずクリティカル」にできるよう、
/// Random を直接使わずインターフェース越しに使う練習です。
/// </summary>
public interface IRandomProvider
{
    /// <summary>min 以上 max 未満の整数</summary>
    int Next(int min, int max);

    /// <summary>0.0 以上 1.0 未満の小数</summary>
    double NextDouble();
}

public class SystemRandomProvider : IRandomProvider
{
    // TODO: System.Random を内部に持って実装する（シード値を渡せるコンストラクタもあると便利）
    public int Next(int min, int max) => throw new NotImplementedException();
    public double NextDouble() => throw new NotImplementedException();
}

// TODO: 発展 — 常に同じ値を返す FixedRandomProvider を作って、計算結果を検証してみよう
