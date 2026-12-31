package catalogue_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/testimages"
)

func hashHex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func TestIntakeImageRemovesHiddenMetadataAndTrailingBytes(t *testing.T) {
	t.Parallel()

	pngBase := testimages.PNG("png-hidden-base")
	pngWithExtra := testimages.InsertPNGChunk(pngBase, "IDAT", "tEXt", []byte("Comment\x00PNG-SECRET"))
	pngWithExtra = testimages.InsertPNGChunk(pngWithExtra, "IDAT", "eXIf", testimages.ExifWithGPSAndOrientation(1))
	pngWithExtra = append(pngWithExtra, []byte("TRAILING-AFTER-PNG")...)

	jpegBase := testimages.JPEG("jpeg-hidden-base")
	jpegWithExtra := testimages.AddJPEGSegment(jpegBase, 0xE1, append([]byte("Exif\x00\x00"), testimages.ExifWithGPSAndOrientation(1)...))
	jpegWithExtra = testimages.AddJPEGSegment(jpegWithExtra, 0xFE, []byte("JPEG-COMMENT"))
	jpegWithExtra = append(jpegWithExtra, []byte("TRAILING-AFTER-JPEG")...)

	webpBase := testimages.WebP("webp-hidden-base")
	webpWithExtra := testimages.AddWebPChunk(webpBase, "EXIF", append([]byte("Exif\x00\x00"), testimages.ExifWithGPSAndOrientation(1)...))
	webpWithExtra = testimages.AddWebPChunk(webpWithExtra, "XMP ", []byte("WEBP-SECRET"))
	webpWithExtra = append(webpWithExtra, []byte("TRAILING-AFTER-WEBP")...)

	cases := []struct {
		name  string
		input []byte
		base  []byte
		mime  string
		bad   []string
	}{
		{"PNG", pngWithExtra, pngBase, world.ImagePNG, []string{"PNG-SECRET", "GPS-SECRET", "TRAILING-AFTER-PNG"}},
		{"JPEG", jpegWithExtra, jpegBase, world.ImageJPEG, []string{"GPS-SECRET", "JPEG-COMMENT", "TRAILING-AFTER-JPEG"}},
		{"WebP", webpWithExtra, webpBase, world.ImageWebP, []string{"GPS-SECRET", "WEBP-SECRET", "TRAILING-AFTER-WEBP"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			img, err := catalogue.IntakeImage(tc.input, "test image")
			if err != nil {
				t.Fatalf("IntakeImage: %v", err)
			}
			if img.MIMEType != tc.mime {
				t.Fatalf("MIMEType = %q, want %q", img.MIMEType, tc.mime)
			}
			if !bytes.Equal(img.Data, tc.base) {
				t.Fatalf("cleaned bytes differ from base: len %d vs %d", len(img.Data), len(tc.base))
			}
			if img.Hash != hashHex(tc.base) {
				t.Fatalf("Hash = %s, want %s", img.Hash, hashHex(tc.base))
			}
			for _, secret := range tc.bad {
				if bytes.Contains(img.Data, []byte(secret)) {
					t.Errorf("result still holds %q", secret)
				}
			}
			again, err := catalogue.IntakeImage(img.Data, "test image")
			if err != nil {
				t.Fatalf("second IntakeImage: %v", err)
			}
			if !bytes.Equal(again.Data, img.Data) || again.Hash != img.Hash {
				t.Fatal("a cleaned image did not pass again with the same bytes and hash")
			}
		})
	}
}

func TestIntakeImageTurnsOrientationSixUpright(t *testing.T) {
	t.Parallel()
	src := image.NewNRGBA(image.Rect(0, 0, 64, 32))
	for y := range 32 {
		for x := range 64 {
			if x < 32 {
				src.SetNRGBA(x, y, color.NRGBA{R: 255, A: 255})
			} else {
				src.SetNRGBA(x, y, color.NRGBA{B: 255, A: 255})
			}
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, src, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	oriented := testimages.AddJPEGSegment(buf.Bytes(), 0xE1, append([]byte("Exif\x00\x00"), testimages.TIFFOrientation(6)...))
	img, err := catalogue.IntakeImage(oriented, "test image")
	if err != nil {
		t.Fatalf("IntakeImage: %v", err)
	}
	if img.MIMEType != world.ImageJPEG {
		t.Fatalf("MIMEType = %q, want JPEG", img.MIMEType)
	}
	decoded, format, err := image.Decode(bytes.NewReader(img.Data))
	if err != nil || format != "jpeg" {
		t.Fatalf("Decode = (%q, %v)", format, err)
	}
	bounds := decoded.Bounds()
	if bounds.Dx() != 32 || bounds.Dy() != 64 {
		t.Fatalf("rotated size = %dx%d, want 32x64", bounds.Dx(), bounds.Dy())
	}
	topR, _, topB, _ := decoded.At(16, 8).RGBA()
	bottomR, _, bottomB, _ := decoded.At(16, 56).RGBA()
	if topR>>8 < 180 || topB>>8 > 80 {
		t.Fatalf("top pixel = (r=%d, b=%d), want red", topR>>8, topB>>8)
	}
	if bottomB>>8 < 180 || bottomR>>8 > 80 {
		t.Fatalf("bottom pixel = (r=%d, b=%d), want blue", bottomR>>8, bottomB>>8)
	}
	again, err := catalogue.IntakeImage(img.Data, "test image")
	if err != nil || !bytes.Equal(again.Data, img.Data) {
		t.Fatalf("second IntakeImage changed the image: %v", err)
	}
}

func TestIntakeImageShrinksLargeImagesAndKeepsTransparencyPNG(t *testing.T) {
	t.Parallel()

	t.Run("opaque photo becomes high-quality JPEG", func(t *testing.T) {
		t.Parallel()
		large := image.NewPaletted(image.Rect(0, 0, 4000, 3000), color.Palette{color.RGBA{80, 120, 160, 255}})
		var buf bytes.Buffer
		if err := png.Encode(&buf, large); err != nil {
			t.Fatal(err)
		}
		img, err := catalogue.IntakeImage(buf.Bytes(), "test image")
		if err != nil {
			t.Fatalf("IntakeImage: %v", err)
		}
		if img.MIMEType != world.ImageJPEG {
			t.Fatalf("MIMEType = %q, want JPEG", img.MIMEType)
		}
		config, format, err := image.DecodeConfig(bytes.NewReader(img.Data))
		if err != nil || format != "jpeg" {
			t.Fatalf("DecodeConfig = (%q, %v)", format, err)
		}
		if config.Width != 2048 || config.Height != 1536 {
			t.Fatalf("size = %dx%d, want 2048x1536", config.Width, config.Height)
		}
		again, err := catalogue.IntakeImage(img.Data, "test image")
		if err != nil || !bytes.Equal(again.Data, img.Data) || again.Hash != img.Hash {
			t.Fatalf("second IntakeImage changed the image: %v", err)
		}
	})

	t.Run("transparent PNG stays PNG", func(t *testing.T) {
		t.Parallel()
		large := image.NewNRGBA(image.Rect(0, 0, 2500, 8))
		for i := 3; i < len(large.Pix); i += 4 {
			large.Pix[i] = 128
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, large); err != nil {
			t.Fatal(err)
		}
		img, err := catalogue.IntakeImage(buf.Bytes(), "test image")
		if err != nil {
			t.Fatalf("IntakeImage: %v", err)
		}
		if img.MIMEType != world.ImagePNG {
			t.Fatalf("MIMEType = %q, want PNG", img.MIMEType)
		}
		config, format, err := image.DecodeConfig(bytes.NewReader(img.Data))
		if err != nil || format != "png" {
			t.Fatalf("DecodeConfig = (%q, %v)", format, err)
		}
		if config.Width != 2048 || config.Height != 7 {
			t.Fatalf("size = %dx%d, want 2048x7", config.Width, config.Height)
		}
		decoded, err := png.Decode(bytes.NewReader(img.Data))
		if err != nil {
			t.Fatal(err)
		}
		_, _, _, alpha := decoded.At(1024, 3).RGBA()
		if alpha == 0xFFFF {
			t.Fatal("transparency was lost")
		}
		again, err := catalogue.IntakeImage(img.Data, "test image")
		if err != nil || !bytes.Equal(again.Data, img.Data) || again.Hash != img.Hash {
			t.Fatalf("second IntakeImage changed the image: %v", err)
		}
	})

	t.Run("shrunk WebP becomes JPEG or PNG", func(t *testing.T) {
		t.Parallel()
		largeWebP, err := base64.StdEncoding.DecodeString("UklGRiIAAABXRUJQVlA4TBUAAAAvw8kBAAcQ/Y/+BwAU6f9/ieh/ahwA")
		if err != nil {
			t.Fatal(err)
		}
		img, err := catalogue.IntakeImage(largeWebP, "test image")
		if err != nil {
			t.Fatalf("IntakeImage: %v", err)
		}
		if img.MIMEType != world.ImageJPEG && img.MIMEType != world.ImagePNG {
			t.Fatalf("MIMEType = %q, want JPEG or PNG", img.MIMEType)
		}
		config, _, err := image.DecodeConfig(bytes.NewReader(img.Data))
		if err != nil {
			t.Fatal(err)
		}
		if config.Width != 2048 {
			t.Fatalf("width = %d, want 2048", config.Width)
		}
	})
}

func TestIntakeImageRefusesAnimatedImages(t *testing.T) {
	t.Parallel()

	apng := testimages.InsertPNGChunk(testimages.PNG("apng-base"), "IDAT", "acTL", []byte{0, 0, 0, 2, 0, 0, 0, 0})
	animatedWebP, err := base64.StdEncoding.DecodeString("UklGRsQAAABXRUJQVlA4WAoAAAACAAAAAwAAAwAAQU5JTQYAAAAAAAAAAABBTk1GSgAAAAAAAAAAAAMAAAMAAGQAAAJWUDggMgAAADABAJ0BKgQABAABQCYloAADcAD+8ut///mwP/bz/wR6Af//0uD//pcH//S4P/SkAAAAQU5NRkYAAAAAAAAAAAADAAADAABkAAAAVlA4IC4AAAA0AQCdASoEAAQAAAAmJaAAA3AA/vtV4///S4P/+lwf/9Lg/9Lg//rV5Vesq6AA")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		input []byte
	}{
		{"APNG", apng},
		{"animated WebP", animatedWebP},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := catalogue.IntakeImage(tc.input, "test image")
			if !errors.Is(err, errtext.ErrInvalidInput) {
				t.Fatalf("err = %v, want ErrInvalidInput", err)
			}
			if !strings.Contains(err.Error(), "animated images are not supported yet") {
				t.Fatalf("err = %q, want the animated-image message", err)
			}
		})
	}
}

func TestIntakeImageRefusesHugePixelsFromTheHeaderBeforeDecode(t *testing.T) {
	t.Parallel()
	_, err := catalogue.IntakeImage(testimages.FakePNGHeader(100000, 100000), "test image")
	if !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("err = %v, want ErrInvalidInput", err)
	}
	if !strings.Contains(err.Error(), "pixels") {
		t.Fatalf("err = %q, want a pixel-limit message", err)
	}
}

func TestIntakeImageRefusesDamagedAndWrongFiles(t *testing.T) {
	t.Parallel()
	valid := testimages.PNG("damaged-base")
	cases := []struct {
		name  string
		input []byte
		want  string
	}{
		{"wrong bytes", []byte("<svg></svg>"), "PNG, JPEG or WebP"},
		{"truncated PNG", valid[:len(valid)-8], "damaged"},
		{"truncated JPEG", testimages.JPEG("damaged-jpeg")[:20], "damaged"},
		{"truncated WebP", testimages.WebP("damaged-webp")[:16], "damaged"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := catalogue.IntakeImage(tc.input, "test image")
			if !errors.Is(err, errtext.ErrInvalidInput) {
				t.Fatalf("err = %v, want ErrInvalidInput", err)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %q, want %q", err, tc.want)
			}
		})
	}
}

func TestIntakeImageKeepsMinimalAdobeAPP14(t *testing.T) {
	t.Parallel()

	t.Run("CMYK JPEG passes again unchanged", func(t *testing.T) {
		t.Parallel()
		cmyk, err := base64.StdEncoding.DecodeString("/9j/7gAOQWRvYmUAZAAAAAAA/9sAQwACAQEBAQECAQEBAgICAgIEAwICAgIFBAQDBAYFBgYGBQYGBgcJCAYHCQcGBggLCAkKCgoKCgYICwwLCgwJCgoK/8AAFAgACAAIBEMRAE0RAFkRAEsRAP/EAB8AAAEFAQEBAQEBAAAAAAAAAAABAgMEBQYHCAkKC//EALUQAAIBAwMCBAMFBQQEAAABfQECAwAEEQUSITFBBhNRYQcicRQygZGhCCNCscEVUtHwJDNicoIJChYXGBkaJSYnKCkqNDU2Nzg5OkNERUZHSElKU1RVVldYWVpjZGVmZ2hpanN0dXZ3eHl6g4SFhoeIiYqSk5SVlpeYmZqio6Slpqeoqaqys7S1tre4ubrCw8TFxsfIycrS09TV1tfY2drh4uPk5ebn6Onq8fLz9PX29/j5+v/aAA4EQwBNAFkASwAAPwD9/K/n/r+f+v38r//Z")
		if err != nil {
			t.Fatal(err)
		}
		img, err := catalogue.IntakeImage(cmyk, "test image")
		if err != nil {
			t.Fatalf("IntakeImage(CMYK): %v", err)
		}
		if img.MIMEType != world.ImageJPEG {
			t.Fatalf("MIMEType = %q, want JPEG", img.MIMEType)
		}
		if _, _, err := image.Decode(bytes.NewReader(img.Data)); err != nil {
			t.Fatalf("cleaned CMYK JPEG does not decode: %v", err)
		}
		again, err := catalogue.IntakeImage(img.Data, "test image")
		if err != nil {
			t.Fatalf("second IntakeImage(CMYK output): %v", err)
		}
		if !bytes.Equal(again.Data, img.Data) || again.Hash != img.Hash {
			t.Fatal("cleaned CMYK JPEG did not pass again with the same bytes and hash")
		}
	})

	t.Run("RGB JPEG with transform zero and component ids 1, 2, 3 keeps its colours", func(t *testing.T) {
		t.Parallel()
		rgb, err := base64.StdEncoding.DecodeString("/9j/7gAOQWRvYmUAZAAAAAAA/9sAQwACAQEBAQECAQEBAgICAgIEAwICAgIFBAQDBAYFBgYGBQYGBgcJCAYHCQcGBggLCAkKCgoKCgYICwwLCgwJCgoK/8AAEQgACAAIAwERAAIRAAMRAP/EAB8AAAEFAQEBAQEBAAAAAAAAAAABAgMEBQYHCAkKC//EALUQAAIBAwMCBAMFBQQEAAABfQECAwAEEQUSITFBBhNRYQcicRQygZGhCCNCscEVUtHwJDNicoIJChYXGBkaJSYnKCkqNDU2Nzg5OkNERUZHSElKU1RVVldYWVpjZGVmZ2hpanN0dXZ3eHl6g4SFhoeIiYqSk5SVlpeYmZqio6Slpqeoqaqys7S1tre4ubrCw8TFxsfIycrS09TV1tfY2drh4uPk5ebn6Onq8fLz9PX29/j5+v/aAAwDAQACAAMAAD8A/SCvzvr8d6//2Q==")
		if err != nil {
			t.Fatal(err)
		}
		// The 12-byte Adobe header is minimal; bytes after it are hidden metadata the check drops.
		withExtra := testimages.AddJPEGSegment(rgb, 0xEE, append([]byte{'A', 'd', 'o', 'b', 'e', 0, 100, 0, 0, 0, 0, 0}, []byte("APP14-SECRET")...))
		img, err := catalogue.IntakeImage(withExtra, "test image")
		if err != nil {
			t.Fatalf("IntakeImage(RGB Adobe): %v", err)
		}
		if bytes.Contains(img.Data, []byte("APP14-SECRET")) {
			t.Fatal("cleaned JPEG still holds extra APP14 bytes")
		}
		decoded, err := jpeg.Decode(bytes.NewReader(img.Data))
		if err != nil {
			t.Fatalf("cleaned RGB Adobe JPEG decode: %v", err)
		}
		r, g, b, _ := decoded.At(4, 4).RGBA()
		if r>>8 < 170 || g>>8 < 35 || g>>8 > 90 || b>>8 < 10 || b>>8 > 60 {
			t.Fatalf("pixel = (%d,%d,%d), want about (200,60,30)", r>>8, g>>8, b>>8)
		}
		again, err := catalogue.IntakeImage(img.Data, "test image")
		if err != nil || !bytes.Equal(again.Data, img.Data) || again.Hash != img.Hash {
			t.Fatalf("second IntakeImage(RGB Adobe) changed the image: %v", err)
		}
	})

}

func TestIntakeImageKeepsColourProfilesAndCapsTheirSize(t *testing.T) {
	t.Parallel()

	t.Run("PNG colour chunks survive", func(t *testing.T) {
		t.Parallel()
		pngBase := testimages.PNG("png-colour")
		withColour := testimages.InsertPNGChunk(pngBase, "IDAT", "gAMA", []byte{0, 0, 0x39, 0x10})
		withColour = testimages.InsertPNGChunk(withColour, "IDAT", "cHRM", make([]byte, 32))
		withColour = testimages.InsertPNGChunk(withColour, "IDAT", "sRGB", []byte{0})
		withColour = testimages.InsertPNGChunk(withColour, "IDAT", "iCCP", []byte("profile\x00\x00ICC-PROFILE-DATA"))
		img, err := catalogue.IntakeImage(withColour, "test image")
		if err != nil {
			t.Fatalf("IntakeImage(PNG colour): %v", err)
		}
		for _, chunk := range []string{"gAMA", "cHRM", "sRGB", "iCCP"} {
			if !bytes.Contains(img.Data, []byte(chunk)) {
				t.Errorf("cleaned PNG lost %s chunk", chunk)
			}
		}
		again, err := catalogue.IntakeImage(img.Data, "test image")
		if err != nil || !bytes.Equal(again.Data, img.Data) || again.Hash != img.Hash {
			t.Fatalf("second IntakeImage(PNG colour) changed the image: %v", err)
		}
	})

	t.Run("JPEG ICC profile parts survive", func(t *testing.T) {
		t.Parallel()
		jpegBase := testimages.JPEG("jpeg-icc")
		part1 := append([]byte("ICC_PROFILE\x00"), 1, 2)
		part1 = append(part1, []byte("ICC-PART-ONE")...)
		part2 := append([]byte("ICC_PROFILE\x00"), 2, 2)
		part2 = append(part2, []byte("ICC-PART-TWO")...)
		withICC := testimages.AddJPEGSegment(jpegBase, 0xE2, part1)
		withICC = testimages.AddJPEGSegment(withICC, 0xE2, part2)
		img, err := catalogue.IntakeImage(withICC, "test image")
		if err != nil {
			t.Fatalf("IntakeImage(JPEG ICC): %v", err)
		}
		for _, part := range []string{"ICC-PART-ONE", "ICC-PART-TWO"} {
			if !bytes.Contains(img.Data, []byte(part)) {
				t.Errorf("cleaned JPEG lost %s", part)
			}
		}
		again, err := catalogue.IntakeImage(img.Data, "test image")
		if err != nil || !bytes.Equal(again.Data, img.Data) || again.Hash != img.Hash {
			t.Fatalf("second IntakeImage(JPEG ICC) changed the image: %v", err)
		}
	})

	t.Run("WebP ICCP survives", func(t *testing.T) {
		t.Parallel()
		webpBase := testimages.WebP("webp-icc")
		cfg, _, err := image.DecodeConfig(bytes.NewReader(webpBase))
		if err != nil {
			t.Fatal(err)
		}
		var imageChunk []byte
		var imageID string
		for off := 12; off+8 <= len(webpBase); {
			id := string(webpBase[off : off+4])
			size := int(binary.LittleEndian.Uint32(webpBase[off+4 : off+8]))
			padded := size + size%2
			if id == "VP8 " || id == "VP8L" {
				imageID = id
				imageChunk = webpBase[off+8 : off+8+size]
				break
			}
			off += 8 + padded
		}
		if imageID == "" {
			t.Fatal("WebP test image has no image chunk")
		}
		w, h := uint32(cfg.Width-1), uint32(cfg.Height-1)
		vp8x := []byte{0x20, 0, 0, 0, byte(w), byte(w >> 8), byte(w >> 16), byte(h), byte(h >> 8), byte(h >> 16)}
		var buf bytes.Buffer
		buf.WriteString("RIFF")
		buf.Write([]byte{0, 0, 0, 0})
		buf.WriteString("WEBP")
		appendChunk := func(id string, payload []byte) {
			buf.WriteString(id)
			_ = binary.Write(&buf, binary.LittleEndian, uint32(len(payload)))
			buf.Write(payload)
			if len(payload)%2 == 1 {
				buf.WriteByte(0)
			}
		}
		appendChunk("VP8X", vp8x)
		appendChunk("ICCP", []byte("WEBP-ICC-PROFILE"))
		appendChunk(imageID, imageChunk)
		out := buf.Bytes()
		binary.LittleEndian.PutUint32(out[4:8], uint32(len(out)-8))
		img, err := catalogue.IntakeImage(out, "test image")
		if err != nil {
			t.Fatalf("IntakeImage(WebP ICCP): %v", err)
		}
		if !bytes.Contains(img.Data, []byte("ICCP")) || !bytes.Contains(img.Data, []byte("WEBP-ICC-PROFILE")) {
			t.Fatal("cleaned WebP lost ICCP chunk")
		}
		again, err := catalogue.IntakeImage(img.Data, "test image")
		if err != nil || !bytes.Equal(again.Data, img.Data) || again.Hash != img.Hash {
			t.Fatalf("second IntakeImage(WebP ICCP) changed the image: %v", err)
		}
	})

	t.Run("colour profile over the cap is refused", func(t *testing.T) {
		t.Parallel()
		big := testimages.InsertPNGChunk(testimages.PNG("png-big-icc"), "IDAT", "iCCP", bytes.Repeat([]byte{1}, catalogue.MaxImageColorBytes+1))
		_, err := catalogue.IntakeImage(big, "test image")
		if !errors.Is(err, errtext.ErrInvalidInput) || !strings.Contains(err.Error(), "colour profile") {
			t.Fatalf("err = %v, want colour profile refusal", err)
		}
	})
}

func TestIntakeImageDropsTrailingIDATAndWebPChunks(t *testing.T) {
	t.Parallel()

	pngBase := testimages.PNG("png-trailing-idat")
	pngWithLate := testimages.InsertPNGChunk(pngBase, "IEND", "IDAT", []byte("PNG-LATE-IDAT-SECRET"))
	if _, err := catalogue.IntakeImage(pngWithLate, "test image"); err != nil {
		t.Fatalf("input with trailing IDAT should decode: %v", err)
	}
	img, err := catalogue.IntakeImage(pngWithLate, "test image")
	if err != nil {
		t.Fatalf("IntakeImage(trailing IDAT): %v", err)
	}
	if bytes.Contains(img.Data, []byte("PNG-LATE-IDAT-SECRET")) || !bytes.Equal(img.Data, pngBase) {
		t.Fatalf("cleaned PNG did not drop the trailing IDAT chunk")
	}

	webpBase := testimages.WebP("webp-trailing-chunk")
	webpLate := testimages.AddWebPChunk(webpBase, "VP8L", []byte("WEBP-LATE-CHUNK-SECRET"))
	webpImg, err := catalogue.IntakeImage(webpLate, "test image")
	if err != nil {
		t.Fatalf("IntakeImage(trailing WebP chunk): %v", err)
	}
	if bytes.Contains(webpImg.Data, []byte("WEBP-LATE-CHUNK-SECRET")) || !bytes.Equal(webpImg.Data, webpBase) {
		t.Fatalf("cleaned WebP did not drop the chunk after the image data")
	}
}

func TestIntakeImageDropsJPEGStrayBytesBetweenSegments(t *testing.T) {
	t.Parallel()
	base := testimages.JPEG("jpeg-stray")
	withStray := append([]byte(nil), base[:2]...)
	withStray = append(withStray, []byte("STRAY-BETWEEN-SEGMENTS")...)
	withStray = append(withStray, base[2:]...)
	if _, _, err := image.Decode(bytes.NewReader(withStray)); err != nil {
		t.Fatalf("input with stray bytes should decode: %v", err)
	}
	img, err := catalogue.IntakeImage(withStray, "test image")
	if err != nil {
		t.Fatalf("IntakeImage(JPEG stray bytes): %v", err)
	}
	if bytes.Contains(img.Data, []byte("STRAY-BETWEEN-SEGMENTS")) || !bytes.Equal(img.Data, base) {
		t.Fatalf("cleaned JPEG did not drop the stray bytes")
	}
}

func TestIntakeImageAppliesPNGExifOrientation(t *testing.T) {
	t.Parallel()
	src := image.NewNRGBA(image.Rect(0, 0, 64, 32))
	for y := range 32 {
		for x := range 64 {
			if x < 32 {
				src.SetNRGBA(x, y, color.NRGBA{R: 255, A: 255})
			} else {
				src.SetNRGBA(x, y, color.NRGBA{B: 255, A: 255})
			}
		}
	}
	src.SetNRGBA(0, 0, color.NRGBA{A: 128})
	var buf bytes.Buffer
	if err := png.Encode(&buf, src); err != nil {
		t.Fatal(err)
	}
	withExif := testimages.InsertPNGChunk(buf.Bytes(), "IDAT", "eXIf", testimages.ExifWithGPSAndOrientation(6))
	img, err := catalogue.IntakeImage(withExif, "test image")
	if err != nil {
		t.Fatalf("IntakeImage(PNG eXIf): %v", err)
	}
	if img.MIMEType != world.ImagePNG {
		t.Fatalf("MIMEType = %q, want PNG", img.MIMEType)
	}
	decoded, err := png.Decode(bytes.NewReader(img.Data))
	if err != nil {
		t.Fatal(err)
	}
	bounds := decoded.Bounds()
	if bounds.Dx() != 32 || bounds.Dy() != 64 {
		t.Fatalf("rotated size = %dx%d, want 32x64", bounds.Dx(), bounds.Dy())
	}
	topR, _, topB, _ := decoded.At(16, 8).RGBA()
	bottomR, _, bottomB, _ := decoded.At(16, 56).RGBA()
	if topR>>8 < 180 || topB>>8 > 80 {
		t.Fatalf("top pixel = (r=%d, b=%d), want red", topR>>8, topB>>8)
	}
	if bottomB>>8 < 180 || bottomR>>8 > 80 {
		t.Fatalf("bottom pixel = (r=%d, b=%d), want blue", bottomR>>8, bottomB>>8)
	}
	if bytes.Contains(img.Data, []byte("GPS-SECRET")) || bytes.Contains(img.Data, []byte("eXIf")) {
		t.Fatal("cleaned PNG still holds Exif data")
	}
	again, err := catalogue.IntakeImage(img.Data, "test image")
	if err != nil || !bytes.Equal(again.Data, img.Data) || again.Hash != img.Hash {
		t.Fatalf("second IntakeImage(PNG eXIf) changed the image: %v", err)
	}
}

func TestIntakeImageRefusesOutputTooLargeAfterShrinking(t *testing.T) {
	t.Parallel()
	pal := make(color.Palette, 256)
	for i := range pal {
		pal[i] = color.NRGBA{R: uint8(i * 37), G: uint8(i*91 + 17), B: uint8(i*53 + 201), A: uint8(i*13 + 7)}
	}
	large := image.NewPaletted(image.Rect(0, 0, 2100, 2100), pal)
	state := uint32(123456789) | 1
	for i := range large.Pix {
		state ^= state << 13
		state ^= state >> 17
		state ^= state << 5
		large.Pix[i] = byte(state)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, large); err != nil {
		t.Fatal(err)
	}
	if buf.Len() > catalogue.MaxImageBytes {
		t.Fatalf("fixture input = %d bytes, want under %d", buf.Len(), catalogue.MaxImageBytes)
	}
	_, err := catalogue.IntakeImage(buf.Bytes(), "test image")
	if !errors.Is(err, errtext.ErrInvalidInput) || !strings.Contains(err.Error(), "too large even after shrinking") {
		t.Fatalf("err = %v, want too-large-after-shrinking refusal", err)
	}
}
