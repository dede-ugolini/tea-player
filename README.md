# Tea Player

<img src="assets/music.svg" width="200" alt="Music Gopher">

A terminal-based music player built with [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Lip Gloss](https://github.com/charmbracelet/lipgloss), and [Beep](https://github.com/gopxl/beep).

## Features

- **MP3 playback** with sample rate resampling
- **10-band parametric equalizer** with real-time gain adjustment
- **Multiple visualizer modes**: bars, bricks, columns, mirrored bars, mirror bricks
- **Playlist management**: shuffle, repeat, next/previous track
- **ID3 tag reading**: title, artist, album, genre
- **Keyboard-driven navigation** with focus system

## Controls

| Key | Function |
|---|---|
| `Tab` / `Shift+Tab` | Cycle focus (playlist, player, equalizer) |
| `↑` / `↓` | Adjust EQ gain / seek bar focus |
| `←` / `→` | Select EQ band / seek track |
| `Enter` | Activate focused control |
| `Space` | Play / pause |
| `n` / `p` | Next / previous track |
| `s` | Stop |
| `z` | Toggle shuffle |
| `r` | Toggle repeat |
| `v` / `V` | Next / previous visualizer mode |
| `Shift+↑/↓/←/→` | Adjust visualizer size / gap |
| `+` / `-` | Volume up / down |
| `q` / `Ctrl+C` | Quit |

## Building

```bash
go build
```

## Running

```bash
./tea-player              # uses default musics/ directory
./tea-player /path/to/music
./tea-player -version
```

## Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — TUI framework
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) — styling
- [Bubbles](https://github.com/charmbracelet/bubbles) — list component
- [Beep](https://github.com/gopxl/beep) — audio playback
- [go-dsp](https://github.com/madelynnblue/go-dsp) — FFT for spectrum analyzer
- [go-tag](https://github.com/dhowden/tag) — ID3 tag parsing

## License

MIT
