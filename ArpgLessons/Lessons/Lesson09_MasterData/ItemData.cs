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

namespace ArpgLessons.Lesson09;

/// <summary>
/// items.json の1件分（DTO）。
/// 読み込んだ後、Lesson06 の ItemDefinition に変換して使う想定です。
/// </summary>
public record ItemData(
    int Id,
    string Name,
    string Type,
    int Width,
    int Height,
    int Price,
    int RequiredLevel,
    int MaxStack,
    int Attack,
    int Defense);
