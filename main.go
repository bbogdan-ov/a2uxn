package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
)

type OutputType string

const (
	OUTPUT_ICN OutputType = "icn"
	OUTPUT_CHR OutputType = "chr"
	OUTPUT_UF2 OutputType = "uf2"
)

const (
	// A single tile width and height in pixels
	TILE_SIZE = 8

	DEFAULT_C0 = "#000000"
	DEFAULT_C1 = "#555555"
	DEFAULT_C2 = "#aaaaaa"
	DEFAULT_C3 = "#ffffff"
)

func fatal(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "ERROR: "+format+"\n", a...)
	os.Exit(1)
}
func warn(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "WARNING: "+format+"\n", a...)
}
func handleErr(err error) {
	if err != nil {
		fatal("%s", err)
	}
}
func handleErrMsg(err error, msg string) {
	if err != nil {
		fatal(msg+": %s", err)
	}
}

func usage() {
	fmt.Printf("USAGE: %s [OPTIONS] <SUBCOMMAND>\n", os.Args[0])
	fmt.Println("SUBCOMMANDS:")
	fmt.Println("    icn <image/path.png>   Convert .png to .icn      (1 bit / 2 color sprite)")
	fmt.Println("    chr <image/path.png>   Convert .png to .chr      (2 bit / 4 color sprite)")
	fmt.Println("    uf2 <font/path.bdf>    Convert .bdf font to .uf2 (1 bit / 2 color font of 256 ASCII chars)")
	fmt.Println("OPTIONS:")
	fmt.Printf("    -c0    0th color in the palette (default %s)", DEFAULT_C0)
	fmt.Printf("    -c1    1st color in the palette (default %s)", DEFAULT_C1)
	fmt.Printf("    -c2    2nd color in the palette (default %s)", DEFAULT_C2)
	fmt.Printf("    -c3    3rd color in the palette (default %s)", DEFAULT_C3)
	fmt.Println("NOTE:")
	fmt.Println("    - Inputing .png for 'icn' and 'chr' sprites should only consist of 3 and 5 colors respectively (including alpha).")
	fmt.Println("    - Alpha is always the 0th color in the palette.")
}

type options struct {
	path    string
	typ     OutputType
	palette [4]uint
}

func main() {
	opts := parseOptions()

	var output []byte

	switch opts.typ {
	case OUTPUT_ICN:
		output = convertSrite(&opts, opts.typ)
	case OUTPUT_CHR:
		output = convertSrite(&opts, opts.typ)
	case OUTPUT_UF2:
		fatal("TODO: 'uf2' format is not implemented yet")
	}

	outputPath := replaceExt(path.Base(opts.path), string(opts.typ))
	os.WriteFile(outputPath, output, 0o644)
}

func parseOptions() options {
	flag.CommandLine.Usage = usage

	color0 := flag.String("c0", "", "")
	color1 := flag.String("c1", "", "")
	color2 := flag.String("c2", "", "")
	color3 := flag.String("c3", "", "")
	flag.Parse()

	if flag.NArg() < 2 {
		usage()
		os.Exit(1)
	}

	opts := options{}

	// Parse args
	switch flag.Args()[0] {
	case "icn":
		opts.typ = OUTPUT_ICN
	case "chr":
		opts.typ = OUTPUT_CHR
	case "uf2":
		opts.typ = OUTPUT_UF2
	default:
		usage()
		os.Exit(1)
	}

	switch opts.typ {
	case OUTPUT_UF2:
		fallthrough
	case OUTPUT_ICN:
		opts.palette[0] = strToHex(*color0, DEFAULT_C0)
		opts.palette[1] = strToHex(*color1, DEFAULT_C3)
		opts.palette[2] = strToHex(*color2, DEFAULT_C0)
		opts.palette[3] = strToHex(*color3, DEFAULT_C0)
	case OUTPUT_CHR:
		opts.palette[0] = strToHex(*color0, DEFAULT_C0)
		opts.palette[1] = strToHex(*color1, DEFAULT_C1)
		opts.palette[2] = strToHex(*color2, DEFAULT_C2)
		opts.palette[3] = strToHex(*color3, DEFAULT_C3)
	}

	opts.path = flag.Args()[1]

	return opts
}

func readImage(opts *options) (image image.Image, width, height int) {
	file, err := os.Open(opts.path)
	handleErr(err)

	image, err = png.Decode(file)
	handleErr(err)

	boundsMin := image.Bounds().Min
	boundsMax := image.Bounds().Max
	width = boundsMax.X - boundsMin.X
	height = boundsMax.Y - boundsMin.Y

	if width <= 0 || height <= 0 {
		fatal("Invalid image size: %dx%d", width, height)
	}

	return
}

func convertSrite(opts *options, typ OutputType) []byte {
	image, width, height := readImage(opts)
	output := make([]byte, 0, (width*height)/8)

	var lastWrongColor uint = 0

	rows := int(math.Ceil(float64(height) / float64(TILE_SIZE)))
	cols := int(math.Ceil(float64(width) / float64(TILE_SIZE)))

	for row := range rows {
		for col := range cols {
			leftBytes := make([]byte, 0, 8)
			rightBytes := make([]byte, 0, 8)

			for tileRow := range TILE_SIZE {
				var rowByte byte = 0
				var rowByte2 byte = 0

				for tileCol := range TILE_SIZE {
					x := col*TILE_SIZE + tileCol
					y := row*TILE_SIZE + tileRow
					hex, a := colorToHex(image.At(x, y))

					color := 0
					if a > 0 {
						color = slices.Index(opts.palette[:], hex)
					}
					if color > 1 && typ == OUTPUT_ICN {
						color = 1
					}

					if color < 0 {
						if lastWrongColor != hex {
							warn("No such color #%x is presented in the palette, pretending it is the 0th color", hex)
							lastWrongColor = hex
						}
						color = 0
					}

					switch typ {
					case OUTPUT_ICN:
						rowByte = (rowByte << 1) | byte(color)
					case OUTPUT_CHR:
						bits := [2]byte{0, 0}

						switch color {
						case 0:
							bits = [2]byte{0, 0}
						case 1:
							bits = [2]byte{1, 0}
						case 2:
							bits = [2]byte{0, 1}
						case 3:
							bits = [2]byte{1, 1}
						}

						rowByte = (rowByte << 1) | bits[0]
						rowByte2 = (rowByte2 << 1) | bits[1]
					}
				}

				switch typ {
				case OUTPUT_ICN:
					output = append(output, rowByte)
				case OUTPUT_CHR:
					leftBytes = append(leftBytes, rowByte)
					rightBytes = append(rightBytes, rowByte2)
				}
			}

			if typ == OUTPUT_CHR {
				output = append(output, leftBytes...)
				output = append(output, rightBytes...)
			}
		}
	}

	return output
}

func strToHex(s, default_ string) uint {
	if len(s) == 0 {
		s = default_
	}

	s = strings.TrimPrefix(s, "#")
	if len(s) != 6 {
		fatal("Invalid color format")
	}

	num, err := strconv.ParseInt(s, 16, 32)
	handleErrMsg(err, "Invalid color format")
	return uint(num)
}

func colorToHex(color color.Color) (hex uint, a uint32) {
	r, g, b, a := color.RGBA()
	r = r * 255 / 0xffff
	g = g * 255 / 0xffff
	b = b * 255 / 0xffff
	return uint((r << 16) | (g << 8) | b), a
}

func replaceExt(path, ext string) string {
	idx := strings.LastIndexByte(path, '.')
	if idx < 0 {
		return path + "." + ext
	} else {
		return path[:idx] + "." + ext
	}
}
