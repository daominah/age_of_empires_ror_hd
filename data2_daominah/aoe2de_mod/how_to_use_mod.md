# How to use AoE2DE mods

Just copy the mod dir to your AoE2DE profile mods folder and start the game,
local mods will be enabled automatically.

And before start a Single-player Skirmish game,
change the `Game Settings` > `Data Mods` > choose the copied mod from the list.

Probably the path is like this:

```
%USERPROFILE%\Games\Age of Empires 2 DE\{your_Steam_ID}\mods\local
```

## Example: an AI script from a forum post

Some AI scripts are shared only as a forum attachment, not in Browse Mods,
like Immortal v1.2c, the zip `Immortal 1.2c.zip` from
`https://forums.aiscripters.com/viewtopic.php?f=8&t=4156`.
To play against it, wrap the files in a local mod:

- Unpack the zip: it holds `Immortal 1_2.per`, the script,
  and `Immortal 1_2.ai`, an empty file the game lists the AI by.
- Create the mod dir with the same layout as a mod from Browse Mods:

  ```
  mods\local\Immortal AI 1.2c\
    info.json
    resources\_common\ai\Immortal 1_2.ai
    resources\_common\ai\Immortal 1_2.per
  ```

- Write `info.json` with the title and the author, for example:

  ```json
  {"Author":"TheMaximalBeing","CacheStatus":0,"Description":"From the forum thread https://forums.aiscripters.com/viewtopic.php?f=8&t=4156","Title":"Immortal AI 1.2c"}
  ```

- Restart the game: it scans the mods folder only at startup.
- In the lobby, pick the AI by its file name, "Immortal 1_2",
  from a player's AI list. No `Data Mods` change is needed.
