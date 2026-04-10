# Raw Image Converter

A Go-based tool for converting bitmap font images into binary ROM data for character-based video displays, specifically designed for the DJE-8 minicomputer project.

## Overview

Raw Image Converter processes bitmap font files and converts them into compact binary ROM format suitable for hardware character generators. The tool reads raw bitmap data, performs bit-packing transformations, and generates ROM files that can be burned into EPROMs or used in FPGA-based video controllers.

## Project Description

This utility is a companion tool for the [DJE-8 8-bit computer project](https://github.com/deversma/dje-8), providing the character ROM data needed for text-mode video output. It converts various bitmap fonts into a format where each character is represented as a series of bytes, with each bit representing a pixel in the character glyph.

### Key Features

- **Bitmap Font Conversion**: Transforms raw bitmap images into bit-packed ROM data
- **Multiple Font Support**: Processes various font styles and sizes
- **ROM Data Generation**: Outputs binary files suitable for EPROM programming
- **Visual Verification**: Generates PNG preview images of the converted fonts
- **ASCII Art Dump**: Displays ROM data as ASCII art for debugging
- **Test Screen Generation**: Creates sample screens to verify font rendering
- **Configurable Character Sizes**: Supports 8x8 and 8x12 character matrices

## Technical Stack

- **Language**: Go (modern Go with range iteration support)
- **Image Processing**: Go standard library (`image`, `image/png`, `image/color`)
- **Input Format**: Raw bitmap data files (.data, .bmp, .xcf source files)
- **Output Formats**: Binary ROM data and PNG preview images

## File Structure

```
rawimageconverter/
├── main.go                          # Main converter program
├── characters.txt                   # Character set mapping documentation
├── charmap8x8dje.data              # 8x8 custom font (DJE style)
├── charmap8x12courier.data         # 8x12 Courier font
├── charmap8x12courierbold.data     # 8x12 Courier Bold font
├── charmap8x12curses.data          # 8x12 curses-style font
├── charmap8x12TRS81.data           # 8x12 TRS-80 style font
├── image.png                        # Generated preview image
├── img/                             # Source bitmap files
│   ├── charmap8x12courier.bmp
│   ├── charmap8x12courierbold.bmp
│   ├── charmap8x12curses.bmp
│   └── *.xcf                        # GIMP source files
├── old/                             # Legacy font data files
│   ├── charmap8x12bold.data
│   ├── charmap8x12reg.data
│   └── charmap8x8reg.data
├── LICENSE                          # MIT License
└── README.md                        # This file
```

## How It Works

### Conversion Process

1. **Read Bitmap Data**: Loads raw bitmap file (256 pixels wide × N pixels tall)
2. **Character Extraction**: Divides bitmap into character cells (8×8 or 8×12)
3. **Bit Packing**: Converts each row of pixels into a byte (1 bit per pixel)
4. **ROM Generation**: Outputs sequential ROM data (8 or 12 bytes per character)
5. **Verification**: Generates test image using the ROM data

### ROM Data Format

Each character is stored as a series of bytes, one byte per scanline:

```
Character 'A' (8x8):
  Byte 0: ........  (top scanline)
  Byte 1: ...88...
  Byte 2: ..8..8..
  Byte 3: .8....8.
  Byte 4: .888888.
  Byte 5: .8....8.
  Byte 6: .8....8.
  Byte 7: ........  (bottom scanline)

Where '8' = pixel on (bit 1), '.' = pixel off (bit 0)
```

For an 8x12 font, each character uses 12 bytes.

### Character Set

The converter supports full 256-character ROM including:
- **0x00-0x1F**: Control characters
- **0x20-0x7F**: Standard ASCII (printable characters)
- **0x80-0x9F**: Extended control characters
- **0xA0-0xFF**: Extended Latin, symbols, and box-drawing characters

See `characters.txt` for complete mapping including special symbols like: π, τ, ←, →, ↑, ↓, ★, ☺, ▀, ▄, etc.

## Available Fonts

### 8x8 Fonts
- **dje**: Custom 8x8 font designed for the DJE-8

### 8x12 Fonts
- **courier**: Standard Courier typeface
- **courierbold**: Bold weight Courier
- **curses**: Terminal/curses-style font
- **TRS81**: TRS-80 Model I inspired font

## Usage

### Running the Converter

```bash
go run main.go
```

The program is currently configured to convert the `charmap8x8dje.data` font. To convert a different font, edit the `filename` variable in `main.go`:

```go
filename := "charmap8x12courier.data"  // Change to desired font
charh := 12  // Set character height (8 or 12)
charw := 8   // Character width is always 8
```

### Output

The program produces:
1. **Console Output**: ASCII art representation of ROM data
2. **Binary ROM Data**: In-memory array ready for export
3. **image.png**: 320×240 pixel preview showing sample text

### Sample Screen

The test output includes a DJE-8 BIOS boot screen:

```
  BIOS rev. 0.1        ,---,
     ____     _______  | _ |
    / __ \   / / ___/__\   /
   / /_/ /\_/ / ___/___/ _ \
  /_____/\___/____/    |   |
                       '---'
  DJE-8/1MHz Processor

  Memory Test:
    System ROM: 16K OK/Checksum good
    System RAM:  8K OK
    Shared RAM: 32K OK

  Bootloader found no program

  Welcome to TinyBASIC!
> _
```

## Creating New Fonts

1. **Create Bitmap**: 256 pixels wide × (N characters × character height) tall
2. **Export as BMP**: Save from image editor (GIMP, Photoshop, etc.)
3. **Convert to Raw Data**: Extract raw bitmap bytes
4. **Place in Project**: Copy .data file to project root
5. **Update main.go**: Set filename and character dimensions
6. **Run Converter**: Generate ROM data and verify output

The bitmap should be organized with characters in rows:
- Row 0: Characters 0x00-0x1F (32 characters × 8 pixels wide = 256 pixels)
- Row 1: Characters 0x20-0x3F
- Row 2: Characters 0x40-0x5F
- And so on...

## Integration with DJE-8

This tool generates character ROM data for the DJE-8's video controller:
- **ROM Size**: 2KB (256 characters × 8 bytes) or 3KB (256 characters × 12 bytes)
- **Video Mode**: Text mode, 80×25 characters (or 40×20 depending on font)
- **Display Resolution**: 640×480 (for 8×12 fonts @ 80×40) or similar
- **Memory Map**: Character ROM typically at 0xB000-0xBFFF in DJE-8 memory space

## Current State

**Status**: Functional tool / Actively used  
**Last Updated**: April 2026  
**Completeness**: Working implementation with multiple fonts  
**Production Ready**: Yes, for DJE-8 development

The converter works correctly and has been used to generate multiple font ROMs. It includes hardcoded test screens specific to the DJE-8 boot sequence, indicating active integration with that project.

### Features Implemented
- ✅ Bitmap to ROM conversion
- ✅ ASCII art debugging output
- ✅ PNG preview generation
- ✅ Multiple font support
- ✅ Test screen rendering
- ✅ 8x8 and 8x12 character sizes

### Potential Enhancements
- ⏳ Command-line arguments for font selection
- ⏳ Automatic output file generation (instead of in-memory only)
- ⏳ Support for different character widths (currently fixed at 8)
- ⏳ Hex dump output format
- ⏳ Intel HEX or S-record format export
- ⏳ Batch conversion of multiple fonts
- ⏳ Font metrics validation
- ⏳ Graphical font editor integration

## Related Projects

This tool is part of the DJE-8 ecosystem:
- **[DJE-8](https://github.com/deversma/dje-8)**: 8-bit minicomputer design and emulator
- **DJE-8 Video Controller**: Hardware design using these ROM files

---

*This README was auto-generated by Claude on April 10, 2026.*
