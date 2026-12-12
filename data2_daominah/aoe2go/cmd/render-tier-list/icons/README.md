# Icons for the tier list images

Copied from the AoE2 DE Steam install on 2026-12-12 (Update 188329),
only for the 56 AoE2 civilizations:
Return of Rome and Chronicles civilizations are left out.
Not byte copies: the shields are upscaled,
and every icon is compressed to a 256-color palette (see "Compression").

`{AoE2DEInstallDir}` is the game install folder,
`steamapps\common\AoE2DE` inside the Steam library.
"The game `civilizations.json`" below is
`{AoE2DEInstallDir}\resources\_common\dat\civilizations.json`,
also copied in `data/dat_original_from_game`.

| Folder here     | Source under `{AoE2DEInstallDir}`             | Files | Image         | Size   |
|-----------------|-----------------------------------------------|-------|---------------|--------|
| `civs/`         | `widgetui\textures\menu\civs\`                | 56    | PNG 416 x 416 | 3.3 MB |
| `unique_units/` | `resources\_common\wpfg\resources\uniticons\` | 85    | PNG 256 x 256 | 2.8 MB |
| `regional_units/` | `widgetui\textures\ingame\units\` (DDS)  | 2     | PNG 256 x 256 | 51 KB  |
| `unit_on_civ/`  | built here from the 3 folders above           | 111   | PNG 416 x 416 | 7.1 MB |

The game files are the largest versions in the install:
the other civilization images are gray sketches or history illustrations,
and the unit icons are 256 x 256, except the Dragon Ship at 512 x 512.

## civs

The colored civilization shields of the game menus,
file names kept as in the game.

- **Upscaled 4 times**, from the game 104 x 104 to 416 x 416, transparency kept,
  so a tier list cell of about 128 pixels scales them down instead of up.
- **Named by the civilization `internal_name` in lowercase**,
  from the game `civilizations.json`, e.g. `indians.png` for Hindustanis.
- The game folder also holds Return of Rome and Chronicles shields,
  e.g. `lacviet.png`, `spartans.png`: not copied.

## unique_units

The unit icons the game shows in its civilization screens,
renamed from `{iconId}_50730.png` to `{unitName}_{iconId}.png`,
e.g. `099_50730.png` to `magyar_huszar_099.png`.

- **`{iconId}` is the unit icon ID** of the `.dat`, the same number as the game file name.
- **`{unitName}` is the English name** in snake_case:
  the game `civilizations.json` pairs each `unique_unit_image_paths` entry
  with a `unique_unit_string_ids` name,
  e.g. `war_chariot_435.png` from "War Chariot (Focus Fire)", the mode left out.
- Covered: the Castle unique units of the 56 AoE2 civilizations,
  plus the other units the game lists there, e.g. `winged_hussar_371.png`.
- The game folder also holds Chronicles units and 2 lobby images: not copied.
- **Generic units are not here**, e.g. the Hussar:
  their icons are only in `widgetui\textures\ingame\units\{iconId}_50730.DDS`,
  256 x 256 DDS, 794 files, 154 MB.

## regional_units

Regional units picked by the user, converted from the in-game DDS icons
`{iconId}_50730.DDS` and renamed `{unitName}_{iconId}.png` as above:
`mounted_crossbowman_900.png` and `heavy_mounted_crossbowman_901.png`.

- **The player color areas stay white** (user, 2026-12-12), e.g. the saddle cloth:
  the game tints them in play, unlike the unique unit icons drawn in blue.
- **The icon ID is the `Picture Index`** of the unit node in the game tech trees,
  `{AoE2DEInstallDir}\resources\_common\dat\CivTechTrees\{CIV}.json`,
  also copied in `data/dat_original_from_game`.
  The same files list which civilizations have a regional unit: node type "RegionalUnit".
- The game has 34 regional units (Camel Rider, Steppe Lancer, Battle Elephant, ...);
  add one the same way, then rebuild `unit_on_civ/`.

## unit_on_civ

Each unique unit drawn on its civilization shield,
built once by `go run ./cmd/generate-unit-on-civ`, not on every tier list render.
The tier list draws these for a unique unit row, and the plain shield for the other rows.

- **Named `{civ}_{unitName}_{iconId}.png`**, e.g. `magyars_magyar_huszar_099.png`.
- **One image per civilization with the unit**:
  a unique unit for the civilizations listing it in the game `civilizations.json`
  (the Winged Hussar has 2, Lithuanians and Poles),
  a regional unit for the civilizations whose tech tree has it
  (Mounted Crossbowman 15, Heavy Mounted Crossbowman 10).
- **The unit's black background is made transparent** where it touches the icon edge:
  every channel at 16 or below, so dark parts inside the unit stay.
  The cut is softened by a 1 pixel blur.
- **The unit keeps its native 256 x 256** at the bottom right of the 416 x 416 shield;
  only the 512 x 512 Dragon Ship is scaled down.
- The step writes full color; compress the result as below.

## Compression

Quantized to a 256-color palette with ImageMagick 6,
21 MB down to 6.1 MB:

```bash
convert {input} -strip +dither -colors 256 \
  -define png:compression-level=9 -define png:compression-filter=5 \
  -define png:exclude-chunks=date,time PNG8:{output}
```

- **No visible change** at the drawn size: about 38 dB PSNR vs the full-color files.
- **Soft edges kept**: the shields keep 31 transparency levels, not only on or off.
- Lossless recompression alone saved only 8%, not worth it.

## After a game patch

- Copy the shields again, the AoE2 civilizations only (`era` "base" in the game `civilizations.json`),
  and upscale them 4 times.
- Copy the unique unit icons again, renaming them as above.
- Compress both as above.
- Rebuild `unit_on_civ/` with `go run ./cmd/generate-unit-on-civ`, then compress it as above.
- A new civilization brings its file names in the game `civilizations.json`.
