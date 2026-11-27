// =============================================================================
//  ArpgLessons - Lesson01: ゲームループとコンソール入出力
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

namespace ArpgLessons.Lesson01;

/// <summary>
/// 文字列入力を InputCommand に変換する。
/// </summary>
public static class InputParser
{
    /// <summary>
    /// 入力文字列をコマンドに変換する。
    /// </summary>
    /// <param name="input">Console.ReadLine() の結果（null の可能性あり）</param>
    /// <returns>対応するコマンド。該当なしは InputCommand.None</returns>
    public static InputCommand Parse(string? input)
    {
        // TODO: 例) "w" → MoveUp, "a" → MoveLeft, "q" → Quit など
        // ヒント: switch 式 / string.Trim() / ToLowerInvariant()
        throw new NotImplementedException();
    }
}
