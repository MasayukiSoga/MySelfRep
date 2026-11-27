# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

`ArpgLessons` is a C# (.NET 8) console solution for JetBrains Rider, used as **learning material**.
It is a lesson-by-lesson skeleton of an action RPG whose features were *predicted from observing the
freeware game ShadowFlare*. It intentionally contains **no reference implementations**: method bodies
are `TODO` comments + `throw new NotImplementedException()` for the user to write themselves.
Do not fill in implementations unless the user explicitly asks. Keep all comments/docs in Japanese,
and keep the title header (stating the ShadowFlare-observation origin) at the top of every `.cs` file.

## Commands

- Build: `dotnet build ArpgLessons.sln`
- Run (lesson menu): `dotnet run --project ArpgLessons`
- There are no tests yet.

## Architecture

- `ArpgLessons/Program.cs` — lesson selection menu; catches `NotImplementedException` and prints where.
- `ArpgLessons/Core/ILesson.cs` — each lesson's `LessonXX` class implements this; register new ones in `Program.Lessons`.
- `ArpgLessons/Lessons/LessonXX_*/` — namespace `ArpgLessons.LessonXX`. Later lessons depend on earlier
  ones' types (e.g. Lesson04 uses Lesson03 `Character`, Lesson14 `GameSession` wires everything via events).
- `ArpgLessons/Data/*.json` — fictional sample master data, copied to output, loaded in Lesson09.
