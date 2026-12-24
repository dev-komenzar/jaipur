package converter

import (
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"

	"github.com/gen2brain/avif"
	"github.com/gen2brain/webp"
	"github.com/nickalie/go-mozjpegbin"
)

// transcodeFormat is an image format that must be decoded to PNG before
// mozjpeg can compress it.
type transcodeFormat struct {
	name         string
	DecodeConfig func(io.Reader) (image.Config, error)
	Decode       func(io.Reader) (image.Image, error)
}

var transcodeFormats = []transcodeFormat{
	{name: "AVIF", DecodeConfig: avif.DecodeConfig, Decode: avif.Decode},
	{name: "WebP", DecodeConfig: webp.DecodeConfig, Decode: webp.Decode},
}

// detectTranscodeFormat returns the transcode format matching the file at path,
// or nil when the file is not in a transcoded format.
func detectTranscodeFormat(path string) *transcodeFormat {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()

	for i := range transcodeFormats {
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			return nil
		}
		if _, err := transcodeFormats[i].DecodeConfig(f); err == nil {
			return &transcodeFormats[i]
		}
	}
	return nil
}

// convertToPNG decodes inputPath with the given format and writes a temporary
// PNG file, returning its path.
func convertToPNG(inputPath string, format *transcodeFormat) (string, error) {
	f, err := os.Open(inputPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	img, err := format.Decode(f)
	if err != nil {
		return "", err
	}

	tmpFile, err := os.CreateTemp("", "transcode-*.png")
	if err != nil {
		return "", err
	}
	defer tmpFile.Close()

	if err := png.Encode(tmpFile, img); err != nil {
		os.Remove(tmpFile.Name())
		return "", err
	}

	return tmpFile.Name(), nil
}

// runMozjpeg converts a single image to JPEG using mozjpeg.
// inputPath is the full path to the source image.
// outputDir is the directory to write the converted file into.
// outputName is the predetermined output file name (including the .jpg extension).
func runMozjpeg(inputPath string, outputDir string, outputName string, q uint) error {
	outputPath := filepath.Join(outputDir, outputName)

	actualInput := inputPath
	if format := detectTranscodeFormat(inputPath); format != nil {
		pngPath, err := convertToPNG(inputPath, format)
		if err != nil {
			return fmt.Errorf("converting %s %v: %v", format.name, inputPath, err)
		}
		defer os.Remove(pngPath)
		actualInput = pngPath
	}

	mozjpegbin.SkipDownload()
	err := mozjpegbin.NewCJpeg().Quality(q).
		InputFile(actualInput).
		OutputFile(outputPath).
		Run()
	if err != nil {
		return fmt.Errorf("processing %v: %v", inputPath, err)
	}
	return nil
}
