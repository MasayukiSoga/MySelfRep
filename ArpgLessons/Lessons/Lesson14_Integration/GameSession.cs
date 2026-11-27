// =============================================================================
//  ArpgLessons - Lesson14: 総まとめ ― ミニARPGを組み立てる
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

using ArpgLessons.Lesson03;
using ArpgLessons.Lesson04;
using ArpgLessons.Lesson05;
using ArpgLessons.Lesson07;
using ArpgLessons.Lesson08;
using ArpgLessons.Lesson09;
using ArpgLessons.Lesson10;
using ArpgLessons.Lesson11;
using ArpgLessons.Lesson12;

namespace ArpgLessons.Lesson14;

/// <summary>
/// ここまでの部品をまとめて「1つのゲーム」として動かすクラス。
/// どの部品がどの部品のイベントを聞くか、繋ぎ方を設計するのが最大のテーマです。
/// </summary>
public class GameSession
{
    public MasterDataRepository Master { get; private set; }
    public Player Player { get; private set; }
    public LevelSystem Level { get; private set; }
    public GridInventory Inventory { get; private set; }
    public Encyclopedia<int> MonsterBook { get; private set; }
    public Encyclopedia<int> ItemBook { get; private set; }
    public QuestLog Quests { get; private set; }
    public Wallet Wallet { get; private set; }
    public BattleSystem Battle { get; private set; }
    public FieldMap? CurrentMap { get; private set; }
    public Companion? Companion { get; private set; }

    /// <summary>新しいゲームを始める。</summary>
    public void StartNewGame(string playerName, JobClass job)
    {
        // TODO:
        //  1. マスターデータを読み込む（Lesson09）
        //  2. 各部品を new する
        //  3. 図鑑に全IDを登録（Lesson08）
        //  4. イベントを繋ぐ（下の WireEvents）
        throw new NotImplementedException();
    }

    /// <summary>
    /// 部品同士をイベントで繋ぐ。
    /// 例) モンスター撃破 → 経験値 / お金 / 図鑑 / 依頼 / ドロップ
    /// </summary>
    private void WireEvents()
    {
        // TODO
        throw new NotImplementedException();
    }

    /// <summary>メインループ（Lesson01 の GameLoop を発展させる）</summary>
    public void Run()
    {
        // TODO: 町 ⇔ 狩り場の移動、戦闘、ショップ、セーブ … を順番に足していく
        throw new NotImplementedException();
    }
}
