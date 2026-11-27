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

using ArpgLessons.Lesson02;

namespace ArpgLessons.Lesson03;

/// <summary>
/// プレイヤー・モンスター・仲間に共通する「キャラクター」の基底クラス。
/// 【観察】プレイヤーもモンスターも「HPがある」「攻撃する」「倒れる」は共通。
///        違うところ（操作方法・AI・報酬など）は派生クラスで表現します。
/// </summary>
public abstract class Character
{
    public string Name { get; }
    public int Level { get; protected set; }
    public BaseStats Stats { get; }
    public Gauge Hp { get; protected set; }

    protected Character(string name, int level, BaseStats stats)
    {
        // TODO: フィールドを初期化し、StatCalculator で Hp を作る
        throw new NotImplementedException();
    }

    public bool IsAlive => throw new NotImplementedException(); // TODO

    /// <summary>ダメージを受ける。派生クラスで上書きして「仰け反り」等を足せる。</summary>
    public virtual void TakeDamage(int amount)
    {
        // TODO
        throw new NotImplementedException();
    }

    /// <summary>1ターン（1フレーム）分の行動。プレイヤーは入力、モンスターはAIで決める。</summary>
    public abstract void TakeTurn();
}
