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
/// 仲間の「頭脳」。状態遷移（ステートマシン）で行動を決める。
/// </summary>
public class CompanionBrain
{
    public CompanionState State { get; private set; } = CompanionState.Follow;

    /// <summary>この距離以上離れたら Return する</summary>
    public double LeashDistance { get; init; } = 8;
    /// <summary>この距離以内に敵がいたら Attack する</summary>
    public double AggroDistance { get; init; } = 4;

    /// <summary>状態が変わったとき (旧状態, 新状態)</summary>
    public event Action<CompanionState, CompanionState>? StateChanged;

    /// <summary>
    /// 状況を見て次の状態を決める。
    /// </summary>
    public void Think(CompanionContext ctx)
    {
        // TODO:
        //  - 現在の State ごとに switch して、遷移条件を書く
        //    例) Follow 中に敵が AggroDistance 内 → Attack
        //        どの状態でもプレイヤーから LeashDistance 以上 → Return
        //        Return 中にプレイヤーに近づいた → Follow
        //  - 状態が変わったら StateChanged を発火
        throw new NotImplementedException();
    }

    /// <summary>
    /// 現在の状態に応じて、次に進む位置を決める（1マス移動）。
    /// </summary>
    public Position DecideNextPosition(CompanionContext ctx)
    {
        // TODO: Follow/Return ならプレイヤーへ、Attack なら敵へ1マス近づく
        throw new NotImplementedException();
    }
}
