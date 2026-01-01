# A to UXN

A small tool to convert .png and [.bdf][] files into the
[UXN compatible formats](https://wiki.xxiivv.com/site/file_formats.html)

[.bdf]: https://en.wikipedia.org/wiki/Glyph_Bitmap_Distribution_Format

**Supported formats:**

- [`png -> icn`](https://wiki.xxiivv.com/site/icn_format.html), 1 bit / 2 colors sprite
- [`png -> chr`](https://wiki.xxiivv.com/site/chr_format.html), 2 bit / 4 colors sprite

[`bdf -> uf2`](https://wiki.xxiivv.com/site/ufx_format.html) is WIP

## Usage

```sh
a2uxn --help
```

## Examples

```sh
# Convert `my-sprite.png` into `my-sprite.icn`
a2uxn icn my-sprite.png

# Convert `my-sprite.png` into `my-sprite.icn` and represent "#ff0000" color in
# the image as 0th color in the UXN palette, and "#00ff00" as 1st color
a2uxn -c0 ff0000 -c1 00ff00 icn my-sprite.png

# Same but for `chr` sprite
a2uxn chr my-4-color-sprite.png
a2uxn -c0 ff0000 -c1 00ff00 -c2 0000ff -c3 ff00ff chr my-4-color-sprite.png
```

## Building

```sh
cd a2uxn
go build .
./a2uxn --help
```

## License

MIT license

Do whatever you want
