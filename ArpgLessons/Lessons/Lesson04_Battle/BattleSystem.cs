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

using ArpgLessons.Lesson03;

namespace ArpgLessons.Lesson04;

/// <summary>
/// 攻撃を実行し、HPへの反映や撃破の通知を行う。
/// </summary>
public class BattleSystem
{
    private readonly DamageCalculator _calculator;

    /// <summary>キャラクターが倒されたときに発生するイベント。
    /// 後で「経験値獲得」「図鑑登録」「クエスト進行」をここに繋ぎます。</summary>
    public event Action<Character /*attacker*/, Character /*defeated*/>? CharacterDefeated;

    public BattleSystem(DamageCalculator calculator)
    {
        _calculator = calculator;
    }

    public AttackResult ExecuteAttack(Character attacker, Character defender)
    {
        // TODO:
        //  1. 死んでいるキャラは攻撃できない／されない
        //  2. _calculator.Calculate で結果を得る
        //  3. 命中なら defender.TakeDamage
        //  4. defender が倒れたら CharacterDefeated?.Invoke(...)
        throw new NotImplementedException();
    }
}
