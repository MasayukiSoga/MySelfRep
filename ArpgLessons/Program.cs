// =============================================================================
//  ArpgLessons - 共通: レッスン選択メニュー（起動用の土台）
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

using ArpgLessons.Core;

namespace ArpgLessons;

/// <summary>
/// レッスン選択メニュー。
/// ここはレッスンを起動するための土台なので実装済みです。
/// 新しいレッスンを自作したら Lessons 配列に追加してください。
/// </summary>
internal static class Program
{
    private static readonly ILesson[] Lessons =
    {
        new Lesson01.Lesson01(),
        new Lesson02.Lesson02(),
        new Lesson03.Lesson03(),
        new Lesson04.Lesson04(),
        new Lesson05.Lesson05(),
        new Lesson06.Lesson06(),
        new Lesson07.Lesson07(),
        new Lesson08.Lesson08(),
        new Lesson09.Lesson09(),
        new Lesson10.Lesson10(),
        new Lesson11.Lesson11(),
        new Lesson12.Lesson12(),
        new Lesson13.Lesson13(),
        new Lesson14.Lesson14(),
    };

    private static void Main()
    {
        Console.OutputEncoding = System.Text.Encoding.UTF8;

        while (true)
        {
            Console.WriteLine();
            Console.WriteLine("===== ArpgLessons : レッスン選択 =====");
            foreach (var lesson in Lessons)
            {
                Console.WriteLine($"  {lesson.Number,2}: {lesson.Title}");
            }
            Console.WriteLine("   q: 終了");
            Console.Write("> ");

            var input = Console.ReadLine();
            if (input is null || input.Trim().Equals("q", StringComparison.OrdinalIgnoreCase))
            {
                return;
            }

            if (!int.TryParse(input, out var number))
            {
                Console.WriteLine("番号を入力してください。");
                continue;
            }

            var selected = Array.Find(Lessons, l => l.Number == number);
            if (selected is null)
            {
                Console.WriteLine("そのレッスンはありません。");
                continue;
            }

            Console.WriteLine($"--- Lesson {selected.Number:00}: {selected.Title} ---");
            try
            {
                selected.Run();
            }
            catch (NotImplementedException ex)
            {
                // まだ TODO のままの箇所を呼ぶとここに来ます。どこが未実装か表示します。
                var where = ex.StackTrace?.Split('\n').FirstOrDefault()?.Trim();
                Console.WriteLine($"[未実装] {where}");
                Console.WriteLine("  → この箇所を実装してから、もう一度実行してみましょう。");
            }
        }
    }
}
