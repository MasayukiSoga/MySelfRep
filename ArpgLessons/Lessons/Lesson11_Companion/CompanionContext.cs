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

using ArpgLessons.Lesson10;

namespace ArpgLessons.Lesson11;

/// <summary>
/// AI が判断するために必要な「周りの状況」をまとめたもの。
/// AI に直接ゲーム全体を渡さず、必要な情報だけを渡す設計の練習です。
/// </summary>
/// <param name="CompanionPos">仲間の位置</param>
/// <param name="PlayerPos">プレイヤーの位置</param>
/// <param name="NearestEnemyPos">一番近い敵の位置（いなければ null）</param>
/// <param name="CompanionHpRate">仲間のHP割合 (0.0〜1.0)</param>
public record CompanionContext(
    Position CompanionPos,
    Position PlayerPos,
    Position? NearestEnemyPos,
    double CompanionHpRate);
