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
/// HP / MP のような「0〜最大値」の範囲を持つ値。
/// 【観察】画面の赤い玉・青い玉のように、減ったり回復したりする値です。
/// </summary>
public class Gauge
{
    public int Current { get; private set; }
    public int Max { get; private set; }

    public Gauge(int max)
    {
        // TODO: Max と Current を初期化（max が 0 以下ならどうする？）
        throw new NotImplementedException();
    }

    /// <summary>減らす。0 未満にはならない。実際に減った量を返す。</summary>
    public int Decrease(int amount)
    {
        // TODO: ヒント Math.Max / Math.Clamp
        throw new NotImplementedException();
    }

    /// <summary>増やす。Max を超えない。実際に増えた量を返す。</summary>
    public int Increase(int amount)
    {
        // TODO
        throw new NotImplementedException();
    }

    /// <summary>最大値を変更する（レベルアップ・装備変更時など）。</summary>
    public void SetMax(int newMax, bool keepRatio)
    {
        // TODO: keepRatio が true なら割合を維持して Current を調整
        throw new NotImplementedException();
    }

    public bool IsEmpty => throw new NotImplementedException(); // TODO
    public bool IsFull => throw new NotImplementedException();  // TODO

    // TODO: 表示用に ToString() をオーバーライドすると便利（例: "45/100"）
}
