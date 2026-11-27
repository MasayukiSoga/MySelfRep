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

using ArpgLessons.Core;

namespace ArpgLessons.Lesson04;

public class Lesson04 : ILesson
{
    public int Number => 4;
    public string Title => "戦闘とダメージ計算";

    public void Run()
    {
        // TODO:
        //  1. Player と Monster を作る（Lesson03）
        //  2. BattleSystem を作り、CharacterDefeated に「○○を倒した！」と表示する処理を登録
        //  3. どちらかが倒れるまで交互に ExecuteAttack し、結果を表示
        throw new NotImplementedException();
    }
}
