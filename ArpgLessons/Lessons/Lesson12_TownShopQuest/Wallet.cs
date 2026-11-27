// =============================================================================
//  ArpgLessons - Lesson12: 町 ― ショップと依頼(クエスト)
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

namespace ArpgLessons.Lesson12;

/// <summary>所持金。</summary>
public class Wallet
{
    public long Gold { get; private set; }

    public event Action<long>? GoldChanged;

    public void Add(long amount)
    {
        // TODO: マイナスが渡されたら？ 上限は？
        throw new NotImplementedException();
    }

    /// <summary>足りれば支払って true、足りなければ何もせず false。</summary>
    public bool TrySpend(long amount)
    {
        // TODO
        throw new NotImplementedException();
    }
}
