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
/// ゲーム全体の「1フレーム = 入力 → 更新 → 描画」を繰り返すクラス。
/// 【観察】シャドウフレアはリアルタイムで進行しますが、
///        まずはコンソールで「入力を待つターン制ループ」として作ってみましょう。
/// </summary>
public class GameLoop
{
    private bool _isRunning;
    private int _frameCount;

    /// <summary>
    /// ループを開始する。Quit コマンドが来たら抜ける。
    /// </summary>
    public void Run()
    {
        // TODO:
        //  1. _isRunning を true にする
        //  2. while (_isRunning) で以下を繰り返す
        //     - Render() で現在の状態を表示
        //     - Console.ReadLine() で入力を受け取り InputParser.Parse() で変換
        //     - HandleInput() と Update() を呼ぶ
        throw new NotImplementedException();
    }

    /// <summary>コマンドに応じて状態を変える。</summary>
    private void HandleInput(InputCommand command)
    {
        // TODO: Quit なら _isRunning = false。それ以外は今は表示だけでOK。
        throw new NotImplementedException();
    }

    /// <summary>入力と無関係に毎フレーム進む処理（時間経過など）。</summary>
    private void Update()
    {
        // TODO: _frameCount を進める。後のレッスンでモンスターの行動などをここに足していく。
        throw new NotImplementedException();
    }

    /// <summary>現在の状態を画面に表示する。</summary>
    private void Render()
    {
        // TODO: フレーム数や操作説明を Console.WriteLine で表示
        throw new NotImplementedException();
    }
}
