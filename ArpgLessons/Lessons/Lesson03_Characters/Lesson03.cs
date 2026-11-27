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

using ArpgLessons.Core;

namespace ArpgLessons.Lesson03;

public class Lesson03 : ILesson
{
    public int Number => 3;
    public string Title => "キャラクターと継承 (Player / Monster)";

    public void Run()
    {
        // TODO:
        //  1. Player と Monster を作る
        //  2. List<Character> に両方入れて、foreach で TakeTurn() を呼ぶ（ポリモーフィズム）
        //  3. Monster に TakeDamage して IsAlive の変化を確認
        throw new NotImplementedException();
    }
}
