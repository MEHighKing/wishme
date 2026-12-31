# wishme

Animated ASCII greetings for your terminal: falling snow that settles on the
ground, Christmas trees with blinking lights, passing celebration characters
and your own wish in the middle. For birthdays, there is a big cake with lit
candles.

![Snow falling on "Happy Holidays" between two Christmas trees](docs/images/default.webp)

## Showcase

<table>
  <tr>
    <td width="50%" align="center"><code>wishme -xmas</code><br><img src="docs/images/christmas.webp" alt="Merry Christmas 2026 with a snowman and a gingerbread man walking past"></td>
    <td width="50%" align="center"><code>wishme -newyear</code><br><img src="docs/images/new-year.webp" alt="Happy New Year 2027 with a rocket flying past"></td>
  </tr>
  <tr>
    <td width="50%" align="center"><code>wishme -birthday Highking</code><br><img src="docs/images/birthday.webp" alt="Happy Birthday Highking above a three-tier cake with lit candles"></td>
    <td width="50%" align="center"><code>wishme -wish &quot;Best Wishes&quot;</code><br><img src="docs/images/custom-wish.webp" alt="Best Wishes between two Christmas trees"></td>
  </tr>
</table>

## Usage

```
wishme [options]
```

| Option | What it does |
| --- | --- |
| `-wish TEXT` | Shows your own text. Together with a greeting below, it appears under it. |
| `-xmas` | Shows "Merry Christmas" with the current year. |
| `-newyear` | Shows "Happy New Year" with the year being welcomed. |
| `-birthday [NAME]` | Shows a birthday cake, with the name if you give one. |
| `-snow on\|off` | Turns the snow on or off. |
| `-characters on\|off` | Turns the moving characters on or off. |
| `-version` | Prints the version. |
| `-help` | Prints the help. |

Use only one of `-xmas`, `-newyear` and `-birthday` at a time. The snow and
character options have no effect on the birthday cake.

Press `q`, `Esc` or `Ctrl+C` to quit.

### Examples

```
wishme -wish "Happy Holidays, team!"
wishme -xmas -wish "Love from all of us"
wishme -newyear -snow off
wishme -birthday Alex
```

### Good to know

- The year in `-newyear` is the coming one from July onwards, and the current
  one from January to June.
- Large letters are used for English letters, digits and common punctuation
  when they fit. Other text is shown at normal size.
- A terminal of 80x24 or larger looks best. The scene adapts when you resize.
- Set `NO_COLOR=1` to turn colors off.

## Install

Download the file for your system from the
[releases page](https://github.com/MEHighKing/wishme/releases). On Linux and macOS,
make it executable:

```
chmod +x wishme-linux-amd64
./wishme-linux-amd64 -xmas
```

`SHA256SUMS` holds the checksums of all files:

```
sha256sum --check --ignore-missing SHA256SUMS
```

## Build from source

You need Go 1.26 or newer.

```
git clone https://github.com/MEHighKing/wishme.git
cd wishme
make install
```

This installs `wishme` to `~/.local/bin`. To remove it, run `make uninstall`.

## Security

- A single static binary with no third-party dependencies.
- It does not touch your files, use the network or start other programs.
- Escape sequences, control characters and hidden formatting are removed from
  the text you pass, so a wish or name cannot control the terminal.
- The terminal is restored on exit, also when the program is interrupted.

## License

[MIT](LICENSE)
