// =============================================================================
//  ArpgLessons - Lesson09: マスターデータ(JSON)の読み込み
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

namespace ArpgLessons.Lesson09;

public class Lesson09 : ILesson
{
    public int Number => 9;
    public string Title => "マスターデータ(JSON)の読み込み";

    public void Run()
    {
        // TODO:
        //  1. データフォルダのパスを作る: Path.Combine(AppContext.BaseDirectory, "Data")
        //  2. MasterDataRepository.LoadAll で読み込む
        //  3. 全モンスター・全アイテムを一覧表示
        //  4. 発展: Lesson08 の図鑑に AllMonsterIds を RegisterAll して、図鑑を表示
        throw new NotImplementedException();
    }
}
