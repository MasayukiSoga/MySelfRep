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

using ArpgLessons.Core;

namespace ArpgLessons.Lesson02;

public class Lesson02 : ILesson
{
    public int Number => 2;
    public string Title => "ステータスとゲージ (HP/MP)";

    public void Run()
    {
        // TODO:
        //  1. BaseStats を作って能力値を設定
        //  2. StatCalculator で最大HPを計算し、Gauge を作る
        //  3. Decrease / Increase を何回か呼んで、0未満・最大超えにならないか確認
        throw new NotImplementedException();
    }
}
