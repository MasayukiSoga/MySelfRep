// =============================================================================
//  ArpgLessons - Lesson13: セーブとロード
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

namespace ArpgLessons.Lesson13;

/// <summary>
/// JSON ファイルにセーブする実装。
/// </summary>
public class JsonSaveService : ISaveService
{
    private readonly string _directory;

    public JsonSaveService(string directory)
    {
        // TODO: フォルダが無ければ Directory.CreateDirectory
        throw new NotImplementedException();
    }

    private string GetPath(int slot)
    {
        // TODO: 例) saves/slot1.json
        throw new NotImplementedException();
    }

    public void Save(int slot, SaveData data)
    {
        // TODO:
        //  - JsonSerializer.Serialize（WriteIndented = true で読みやすく）
        //  - 書き込み途中で落ちてもデータが壊れないよう、一時ファイルに書いてから置き換える工夫も考える
        throw new NotImplementedException();
    }

    public SaveData? Load(int slot)
    {
        // TODO: ファイルが無い・壊れている → null を返す？ 例外？
        throw new NotImplementedException();
    }

    public bool Exists(int slot) => throw new NotImplementedException(); // TODO
    public void Delete(int slot) => throw new NotImplementedException(); // TODO
}
