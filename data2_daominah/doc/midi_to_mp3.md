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

High-level steps, for a human or an AI agent to follow:

- Get the tools, portable versions are enough, no install needed:
  - The same SoundFont as above.
  - [FluidSynth](https://github.com/FluidSynth/fluidsynth/releases):
    turns MIDI into WAV, using the SoundFont.
  - [FFmpeg](https://ffmpeg.org/download.html): turns WAV into MP3.
- For each MIDI file in [sound](../../sound):
  - Render it to WAV with FluidSynth: sample rate 48000 Hz, gain 0.25.
  - Encode the WAV to MP3 with FFmpeg: bitrate 128 kb/s.
  - Delete the WAV, it is about 10 times larger than the MP3.
- Check the result: every MIDI file has an MP3, `music{n}` tracks are 2 to 4 minutes long.

Notes:

- **Use the same gain for all tracks**, so quiet tracks stay quieter than loud ones.
  A gain much higher than 0.25 distorts the loudest tracks.
- **128 kb/s is enough**: `music1` to `music16` take about 47 MB in total,
  256 kb/s doubles the size for a difference that is hard to hear.
- **Write the MP3 files outside this repo**, the game only needs the MIDI files.
