# Convert the game music from MIDI to MP3

The game music in [sound](../../sound) is MIDI:
`music1.mid` to `music16.mid`, `open.mid`, `won.mid` and `lost.mid`.
A MIDI file only stores the notes, so a SoundFont (`.sf2` file)
is needed to provide the instrument sounds.

## Manual: play or convert one file with VLC

Set the SoundFont once, after that VLC can play MIDI files:

- Download the SoundFont:
  [GeneralUser-GS.sf2](https://raw.githubusercontent.com/mrbumpy409/GeneralUser-GS/684543d5e5efaef08d02be50dcda8d552478fa60/GeneralUser-GS.sf2)
  (31 MB).
- In VLC, open `Tools` > `Preferences`, choose `All` at the bottom left.
- Search for `MIDI`, select `FluidSynth`.
- Set the SoundFont to the downloaded `.sf2` file, then save.

Convert a file to MP3:

- Open `Media` > `Convert / Save`, add the MIDI file, click `Convert / Save`.
- On the `Profile` line, select the built-in `Audio - MP3` (default already 128 kb/s).
- Choose a destination file, then click `Start`.

## Script: convert all files

Open PowerShell in the root of this repo, then paste the two blocks below.
Nothing needs to be installed or downloaded by hand.

Block 1 downloads the tools to `midi_to_mp3` in your user folder,
about 160 MB, only needed once:

- [GeneralUser GS](https://github.com/mrbumpy409/GeneralUser-GS): the SoundFont.
- [FluidSynth](https://github.com/FluidSynth/fluidsynth): turns MIDI into WAV.
- [FFmpeg](https://github.com/GyanD/codexffmpeg): turns WAV into MP3.

```powershell
$dir = "$HOME\midi_to_mp3"
New-Item -ItemType Directory -Force $dir | Out-Null

function Get-CheckedFile($url, $sha256, $file) {
    curl.exe -fL --retry 5 -o $file $url
    if ((Get-FileHash $file).Hash -ne $sha256) { throw "Bad download: $file" }
}

Get-CheckedFile `
    "https://raw.githubusercontent.com/mrbumpy409/GeneralUser-GS/684543d5e5efaef08d02be50dcda8d552478fa60/GeneralUser-GS.sf2" `
    "9575028c7a1f589f5770fccc8cff2734566af40cd26ed836944e9a5152688cfe" `
    "$dir\GeneralUser-GS.sf2"
Get-CheckedFile `
    "https://github.com/FluidSynth/fluidsynth/releases/download/v2.6.4/fluidsynth-v2.6.4-win10-x64-cpp11.zip" `
    "c61d0a5df1228b67efed6d7265ca51075153f6d7edb5d38bbb5fc4b806282ac4" `
    "$dir\fluidsynth.zip"
Get-CheckedFile `
    "https://github.com/GyanD/codexffmpeg/releases/download/9.1/ffmpeg-9.1-essentials_build.zip" `
    "b9bbbb3acece000cbeec994f856649354e52c773807841e78908374b24d658fd" `
    "$dir\ffmpeg.zip"
Expand-Archive -Force "$dir\fluidsynth.zip" $dir
Expand-Archive -Force "$dir\ffmpeg.zip" $dir
```

Block 2 converts the music, about one minute.
The MP3 files are written to `midi_to_mp3\mp3` in your user folder:

```powershell
$dir = "$HOME\midi_to_mp3"
$fluidsynth = "$dir\fluidsynth-v2.6.4-win10-x64-cpp11\bin\fluidsynth.exe"
$ffmpeg = "$dir\ffmpeg-9.1-essentials_build\bin\ffmpeg.exe"
$soundFont = "$dir\GeneralUser-GS.sf2"

New-Item -ItemType Directory -Force "$dir\mp3" | Out-Null
foreach ($midi in Get-ChildItem "sound\music*.mid") {
    $wav = "$dir\mp3\$($midi.BaseName).wav"
    $mp3 = "$dir\mp3\$($midi.BaseName).mp3"
    & $fluidsynth -ni -q -g 0.25 -r 48000 -F $wav $soundFont $midi.FullName
    & $ffmpeg -loglevel error -y -i $wav -b:a 128k $mp3
    Remove-Item $wav
}
```

- **Running block 2 again overwrites the MP3 files.**
- **Volume** is `-g 0.25`: a much higher value distorts the loudest tracks.
- **128 kb/s is enough**: the 16 tracks take about 47 MB in total,
  256 kb/s doubles the size for a difference that is hard to hear.
- To convert the other three files too, change `music*.mid` to `*.mid`.
