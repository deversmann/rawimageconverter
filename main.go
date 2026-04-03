package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
	"strings"
)

func main() {
	filename := "charmap8x8dje.data"
	// filename := "charmap8x12bold.data"
	// filename := "charmap8x12courier.data"
	// filename := "charmap8x12courierbold.data"
	// filename := "charmap8x12TRS81.data"
	charh := 8
	charw := 8
	numrows := 64 / charh
	numcols := 256 / charw
	romdata := [2048]byte{}
	count := 0
	data, err := os.ReadFile(filename)
	if err != nil {
		log.Fatalf("failed to read file: %s", err)
	}
	for row := range numrows {
		for col := range numcols {
			for line := range charh {
				for pixel := range charw {
					if data[row*256*charh+line*256+col*charw+pixel] == 0 {
						romdata[count] |= 1 << (7 - pixel)
					} else {
						romdata[count] &^= 1 << (7 - pixel)
					}
				}
				count++
			}
		}
	}
	dumpRomData(romdata[:])

	screenTestChars = *generateRomTestStrings(numcols, numrows)
	img := buildScreenImage(romdata[:], screenTestChars, 320, 240, charw, charh)

	f, err := os.Create("image.png")
	if err != nil {
		log.Fatal(err)
	}

	if err := png.Encode(f, img); err != nil {
		f.Close()
		log.Fatal(err)
	}

	if err := f.Close(); err != nil {
		log.Fatal(err)
	}

}

func dumpRomData(data []byte) {
	for _, line := range data {
		binstr := fmt.Sprintf("%08b", line)
		binstr = strings.ReplaceAll(binstr, "0", ".")
		binstr = strings.ReplaceAll(binstr, "1", "8")
		fmt.Println(binstr)
	}
}

func generateRomTestStrings(numcols, numrows int) *[]string {
	retval := make([]string, numrows)
	var sb strings.Builder
	for i := range numrows {
		for j := range numcols {
			sb.WriteRune(rune(i*32 + j))
			fmt.Printf("%0x ", rune(i*32+j))
		}
		retval[i] = sb.String()
		fmt.Println()
		sb.Reset()
	}
	return &retval
}

func buildScreenImage(data []byte, strings []string, w, h, charw, charh int) *image.Gray {
	for i := range strings {
		fmt.Println(strings[i])
		fmt.Println([]byte(strings[i]))
	}
	chars := make([][]rune, h)
	for i := range h {
		chars[i] = make([]rune, w)
	}
	for i, line := range strings {
		if i >= h {
			break
		}
		for j, ch := range line {
			if j >= w {
				break
			}
			chars[i][j] = ch
		}
	}

	theImage := image.NewGray(image.Rect(0, 0, w-1, h-1))
	for i := range h {
		for j := range w {
			// charLine := i % 12
			// charRow := i / 12
			// charCol := j / 8
			// pixelIdx := j % 8
			theChar := chars[i/charh][j/charw]
			if theChar == 0 {
				theImage.Set(j, i, color.Black)
			} else {
				// idxInRom := int(theChar*12) + charLine
				// byteInRom := data[int(theChar*12) + charLine]
				if data[int(theChar)*charh+i%charh]&(1<<(7-j%charw)) == 0 {
					theImage.Set(j, i, color.Black)
				} else {
					theImage.Set(j, i, color.White)
				}
			}
		}
	}

	return theImage
}

var screenTestChars = []string{
	"  BIOS rev. 0.1        ,---,",
	"     ____     _______  | _ |",
	"    / __ \\   / / ___/__\\   /",
	"   / /_/ /\\_/ / ___/___/ _ \\",
	"  /_____/\\___/____/    |   |",
	"                       '---'",
	"  DJE-8/1MHz Processor",
	"",
	"  Memory Test:",
	"    System ROM: 16K OK/Checksum good",
	"    System RAM:  8K OK",
	"    Shared RAM: 32K OK",
	"",
	"  Bootloader found no program",
	"",
	"  Welcome to TinyBASIC!",
	"> _",
	"",
}
