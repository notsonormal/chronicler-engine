package catalogue

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"

	"golang.org/x/image/draw"

	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

var errInvalidImage = errors.New("invalid image")

var pngMagic = []byte("\x89PNG\r\n\x1a\n")

func isAnimatedImage(data []byte, mimeType string) bool {
	switch mimeType {
	case world.ImagePNG:
		return pngAnimated(data)
	case world.ImageWebP:
		return webpAnimated(data)
	default:
		return false
	}
}

func pngAnimated(data []byte) bool {
	if len(data) < len(pngMagic) || !bytes.HasPrefix(data, pngMagic) {
		return false
	}
	for off := len(pngMagic); off+8 <= len(data); {
		size := uint64(binary.BigEndian.Uint32(data[off : off+4]))
		if uint64(off)+12+size > uint64(len(data)) {
			return false
		}
		chunkType := string(data[off+4 : off+8])
		if chunkType == "acTL" {
			return true
		}
		if chunkType == "IEND" {
			return false
		}
		off += 12 + int(size)
	}
	return false
}

type webpChunk struct {
	id        string
	dataStart int
	size      int
}

func webpChunks(data []byte) ([]webpChunk, error) {
	if len(data) < 12 || !bytes.HasPrefix(data, []byte("RIFF")) || !bytes.Equal(data[8:12], []byte("WEBP")) {
		return nil, errInvalidImage
	}
	riffSize := uint64(binary.LittleEndian.Uint32(data[4:8]))
	end := 8 + riffSize
	if end < 12 || end > uint64(len(data)) {
		return nil, errInvalidImage
	}
	var chunks []webpChunk
	for off := uint64(12); off < end; {
		if off+8 > end {
			return nil, errInvalidImage
		}
		size := uint64(binary.LittleEndian.Uint32(data[off+4 : off+8]))
		padded := size + size&1
		dataStart := off + 8
		if dataStart+padded > end {
			return nil, errInvalidImage
		}
		chunks = append(chunks, webpChunk{
			id:        string(data[off : off+4]),
			dataStart: int(dataStart),
			size:      int(size),
		})
		off = dataStart + padded
	}
	return chunks, nil
}

func webpAnimated(data []byte) bool {
	chunks, err := webpChunks(data)
	if err != nil {
		return false
	}
	for _, chunk := range chunks {
		if chunk.id == "ANIM" {
			return true
		}
		if chunk.id == "VP8X" && chunk.size >= 1 && data[chunk.dataStart]&(1<<1) != 0 {
			return true
		}
	}
	return false
}

func imageOrientation(data []byte, mimeType string) int {
	switch mimeType {
	case world.ImagePNG:
		return pngOrientation(data)
	case world.ImageJPEG:
		return jpegOrientation(data)
	case world.ImageWebP:
		return webpOrientation(data)
	default:
		return 0
	}
}

func pngOrientation(data []byte) int {
	if len(data) < len(pngMagic) || !bytes.HasPrefix(data, pngMagic) {
		return 0
	}
	for off := len(pngMagic); off+8 <= len(data); {
		size := uint64(binary.BigEndian.Uint32(data[off : off+4]))
		if uint64(off)+12+size > uint64(len(data)) {
			return 0
		}
		if string(data[off+4:off+8]) == "eXIf" {
			payload := data[off+8 : off+8+int(size)]
			payload = bytes.TrimPrefix(payload, []byte("Exif\x00\x00"))
			if orientation := exifOrientation(payload); orientation != 0 {
				return orientation
			}
		}
		if string(data[off+4:off+8]) == "IEND" {
			return 0
		}
		off += 12 + int(size)
	}
	return 0
}

func jpegOrientation(data []byte) int {
	if len(data) < 2 || data[0] != 0xFF || data[1] != 0xD8 {
		return 0
	}
	for pos := 2; pos < len(data); {
		for pos < len(data) && data[pos] != 0xFF {
			pos++
		}
		if pos >= len(data) {
			return 0
		}
		for pos < len(data) && data[pos] == 0xFF {
			pos++
		}
		if pos >= len(data) {
			return 0
		}
		marker := data[pos]
		pos++
		if marker == 0xD9 || marker == 0xDA {
			return 0
		}
		if marker == 0x01 || (marker >= 0xD0 && marker <= 0xD7) {
			continue
		}
		if pos+2 > len(data) {
			return 0
		}
		segLen := int(binary.BigEndian.Uint16(data[pos : pos+2]))
		if segLen < 2 || pos+segLen > len(data) {
			return 0
		}
		if marker == 0xE1 {
			payload := data[pos+2 : pos+segLen]
			if tiff, ok := bytes.CutPrefix(payload, []byte("Exif\x00\x00")); ok {
				if orientation := exifOrientation(tiff); orientation != 0 {
					return orientation
				}
			}
		}
		pos += segLen
	}
	return 0
}

func webpOrientation(data []byte) int {
	chunks, err := webpChunks(data)
	if err != nil {
		return 0
	}
	for _, chunk := range chunks {
		if chunk.id != "EXIF" {
			continue
		}
		payload := data[chunk.dataStart : chunk.dataStart+chunk.size]
		payload = bytes.TrimPrefix(payload, []byte("Exif\x00\x00"))
		if orientation := exifOrientation(payload); orientation != 0 {
			return orientation
		}
	}
	return 0
}

func exifOrientation(tiff []byte) int {
	if len(tiff) < 8 {
		return 0
	}
	var order binary.ByteOrder
	switch string(tiff[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return 0
	}
	if order.Uint16(tiff[2:4]) != 42 {
		return 0
	}
	ifdOffset := int(order.Uint32(tiff[4:8]))
	if ifdOffset < 8 || ifdOffset+2 > len(tiff) {
		return 0
	}
	count := int(order.Uint16(tiff[ifdOffset : ifdOffset+2]))
	for i := range count {
		entry := ifdOffset + 2 + i*12
		if entry+12 > len(tiff) {
			return 0
		}
		tag := order.Uint16(tiff[entry : entry+2])
		if tag != 0x0112 {
			continue
		}
		typ := order.Uint16(tiff[entry+2 : entry+4])
		n := order.Uint32(tiff[entry+4 : entry+8])
		if typ != 3 || n != 1 {
			return 0
		}
		value := int(order.Uint16(tiff[entry+8 : entry+10]))
		if value >= 1 && value <= 8 {
			return value
		}
		return 0
	}
	return 0
}

func stripImageMetadata(data []byte, mimeType, label string) ([]byte, error) {
	switch mimeType {
	case world.ImagePNG:
		return stripPNG(data, label)
	case world.ImageJPEG:
		return stripJPEG(data, label)
	case world.ImageWebP:
		return stripWebP(data, label)
	default:
		return nil, errInvalidImage
	}
}

type pngChunk struct {
	offset    int
	size      int
	chunkType string
	payload   []byte
}

func parsePNGChunks(data []byte) ([]pngChunk, error) {
	if len(data) < len(pngMagic) || !bytes.HasPrefix(data, pngMagic) {
		return nil, errInvalidImage
	}
	var chunks []pngChunk
	for off := len(pngMagic); off+8 <= len(data); {
		size := uint64(binary.BigEndian.Uint32(data[off : off+4]))
		if uint64(off)+12+size > uint64(len(data)) {
			return nil, errInvalidImage
		}
		end := off + 12 + int(size)
		chunkType := string(data[off+4 : off+8])
		chunks = append(chunks, pngChunk{
			offset:    off,
			size:      int(size),
			chunkType: chunkType,
			payload:   data[off+8 : off+8+int(size)],
		})
		off = end
		if chunkType == "IEND" {
			return chunks, nil
		}
	}
	return nil, errInvalidImage
}

func stripPNG(data []byte, label string) ([]byte, error) {
	chunks, err := parsePNGChunks(data)
	if err != nil {
		return nil, err
	}
	var idat bytes.Buffer
	var idatSizes []int
	colorBytes := 0
	for _, chunk := range chunks {
		if pngIsColorChunk(chunk.chunkType) {
			colorBytes += len(chunk.payload)
			if colorBytes > MaxImageColorBytes {
				return nil, colorProfileTooLarge(label)
			}
		}
		if chunk.chunkType == "IDAT" {
			idat.Write(chunk.payload)
			idatSizes = append(idatSizes, len(chunk.payload))
		}
	}
	keptIDAT, err := pngKeptIDATCount(idat.Bytes(), idatSizes)
	if err != nil {
		return nil, err
	}
	out := append([]byte(nil), pngMagic...)
	idatIndex := 0
	for _, chunk := range chunks {
		if chunk.chunkType == "IDAT" {
			if idatIndex < keptIDAT {
				out = append(out, data[chunk.offset:chunk.offset+12+chunk.size]...)
				idatIndex++
			}
		} else if pngKeepsChunk(chunk.chunkType) {
			out = append(out, data[chunk.offset:chunk.offset+12+chunk.size]...)
		}
		if chunk.chunkType == "IEND" {
			return out, nil
		}
	}
	return nil, errInvalidImage
}

// IDAT chunks after the zlib stream ends are trailing data and are dropped.
func pngKeptIDATCount(idat []byte, sizes []int) (int, error) {
	if len(sizes) == 0 {
		return 0, errInvalidImage
	}
	r := &countingByteReader{data: idat}
	zr, err := zlib.NewReader(r)
	if err != nil {
		return 0, errInvalidImage
	}
	_, copyErr := io.Copy(io.Discard, zr)
	closeErr := zr.Close()
	if copyErr != nil || closeErr != nil {
		return 0, errInvalidImage
	}
	consumed := r.pos
	if consumed <= 0 || consumed > len(idat) {
		return 0, errInvalidImage
	}
	kept := 0
	total := 0
	for _, size := range sizes {
		if total >= consumed {
			break
		}
		if total+size > consumed {
			return 0, errInvalidImage
		}
		total += size
		kept++
	}
	if total != consumed {
		return 0, errInvalidImage
	}
	return kept, nil
}

type countingByteReader struct {
	data []byte
	pos  int
}

func (r *countingByteReader) Read(p []byte) (int, error) {
	if r.pos >= len(r.data) {
		return 0, io.EOF
	}
	n := copy(p, r.data[r.pos:])
	r.pos += n
	return n, nil
}

func (r *countingByteReader) ReadByte() (byte, error) {
	if r.pos >= len(r.data) {
		return 0, io.EOF
	}
	b := r.data[r.pos]
	r.pos++
	return b, nil
}

func pngIsColorChunk(chunkType string) bool {
	switch chunkType {
	case "gAMA", "cHRM", "sRGB", "iCCP":
		return true
	default:
		return false
	}
}

// Keeps only chunks that build pixels or change how they look; metadata chunks such as text, time, physical and EXIF are dropped.
func pngKeepsChunk(chunkType string) bool {
	switch chunkType {
	case "IHDR", "PLTE", "tRNS", "IDAT", "IEND":
		return true
	default:
		return pngIsColorChunk(chunkType)
	}
}

func stripJPEG(data []byte, label string) ([]byte, error) {
	if len(data) < 2 || data[0] != 0xFF || data[1] != 0xD8 {
		return nil, errInvalidImage
	}
	out := []byte{0xFF, 0xD8}
	colorBytes := 0
	for pos := 2; pos < len(data); {
		for pos < len(data) && data[pos] != 0xFF {
			pos++
		}
		if pos >= len(data) {
			return nil, errInvalidImage
		}
		markerStart := pos
		for pos < len(data) && data[pos] == 0xFF {
			pos++
		}
		if pos >= len(data) {
			return nil, errInvalidImage
		}
		marker := data[pos]
		pos++
		if marker == 0x00 {
			continue
		}
		switch {
		case marker == 0xD9:
			out = append(out, data[markerStart:pos]...)
			return out, nil
		case marker == 0xD8:
			return nil, errInvalidImage
		case marker == 0x01 || (marker >= 0xD0 && marker <= 0xD7):
			out = append(out, data[markerStart:pos]...)
			continue
		}
		if pos+2 > len(data) {
			return nil, errInvalidImage
		}
		segLen := int(binary.BigEndian.Uint16(data[pos : pos+2]))
		if segLen < 2 || pos+segLen > len(data) {
			return nil, errInvalidImage
		}
		segEnd := pos + segLen
		if marker == 0xDA {
			out = append(out, data[markerStart:segEnd]...)
			var ok bool
			out, pos, ok = copyJPEGEntropy(out, data, segEnd)
			if !ok {
				return nil, errInvalidImage
			}
			continue
		}
		payload := data[pos+2 : segEnd]
		if marker == 0xEE {
			if len(payload) >= 12 && bytes.HasPrefix(payload, []byte("Adobe")) {
				out = append(out, 0xFF, 0xEE, 0, 14)
				out = append(out, payload[:12]...)
			}
			pos = segEnd
			continue
		}
		if marker == 0xE2 && len(payload) >= 14 && bytes.HasPrefix(payload, []byte("ICC_PROFILE\x00")) {
			colorBytes += len(payload)
			if colorBytes > MaxImageColorBytes {
				return nil, colorProfileTooLarge(label)
			}
			out = append(out, data[markerStart:segEnd]...)
			pos = segEnd
			continue
		}
		if !jpegDropsSegment(marker) {
			out = append(out, data[markerStart:segEnd]...)
		}
		pos = segEnd
	}
	return nil, errInvalidImage
}

func jpegDropsSegment(marker byte) bool {
	return marker == 0xFE || (marker >= 0xE0 && marker <= 0xEF)
}

func copyJPEGEntropy(out, data []byte, pos int) ([]byte, int, bool) {
	for pos < len(data) {
		rel := bytes.IndexByte(data[pos:], 0xFF)
		if rel < 0 {
			return out, pos, false
		}
		if rel > 0 {
			out = append(out, data[pos:pos+rel]...)
			pos += rel
		}
		if pos+1 >= len(data) {
			return out, pos, false
		}
		next := data[pos+1]
		switch {
		case next == 0x00:
			out = append(out, 0xFF, 0x00)
			pos += 2
		case next >= 0xD0 && next <= 0xD7:
			out = append(out, 0xFF, next)
			pos += 2
		default:
			return out, pos, true
		}
	}
	return out, pos, false
}

func stripWebP(data []byte, label string) ([]byte, error) {
	chunks, err := webpChunks(data)
	if err != nil {
		return nil, err
	}
	hasImage := false
	colorBytes := 0
	hasICC := false
	for _, chunk := range chunks {
		if chunk.id == "VP8 " || chunk.id == "VP8L" {
			hasImage = true
			break
		}
		if chunk.id == "ICCP" {
			hasICC = true
			colorBytes += chunk.size
			if colorBytes > MaxImageColorBytes {
				return nil, colorProfileTooLarge(label)
			}
		}
	}
	if !hasImage {
		return nil, errInvalidImage
	}
	out := []byte{'R', 'I', 'F', 'F', 0, 0, 0, 0, 'W', 'E', 'B', 'P'}
	done := false
	for _, chunk := range chunks {
		payload := data[chunk.dataStart : chunk.dataStart+chunk.size]
		switch chunk.id {
		case "VP8X":
			if chunk.size != 10 {
				return nil, errInvalidImage
			}
			flags := append([]byte(nil), payload...)
			flags[0] &^= 1<<3 | 1<<2
			if hasICC {
				flags[0] |= 1 << 5
			} else {
				flags[0] &^= 1 << 5
			}
			appendWebPChunk(&out, "VP8X", flags)
		case "ICCP":
			appendWebPChunk(&out, "ICCP", payload)
		case "ALPH", "VP8 ", "VP8L":
			appendWebPChunk(&out, chunk.id, payload)
			if chunk.id == "VP8 " || chunk.id == "VP8L" {
				done = true
			}
		}
		if done {
			break
		}
	}
	if len(out) == 12 {
		return nil, errInvalidImage
	}
	binary.LittleEndian.PutUint32(out[4:8], uint32(len(out)-8))
	return out, nil
}

func appendWebPChunk(out *[]byte, id string, payload []byte) {
	*out = append(*out, id...)
	*out = binary.LittleEndian.AppendUint32(*out, uint32(len(payload)))
	*out = append(*out, payload...)
	if len(payload)%2 == 1 {
		*out = append(*out, 0)
	}
}

func colorProfileTooLarge(label string) error {
	return invalid(fmt.Sprintf("The %s has more than %d MB of colour profile data", label, MaxImageColorBytes/(1024*1024)))
}

func longestSide(bounds image.Rectangle) int {
	if bounds.Dx() > bounds.Dy() {
		return bounds.Dx()
	}
	return bounds.Dy()
}

func scaleToLongestSide(src image.Image, limit int) image.Image {
	bounds := src.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	var newWidth, newHeight int
	if width >= height {
		newWidth = limit
		newHeight = int((int64(height)*int64(newWidth) + int64(width)/2) / int64(width))
	} else {
		newHeight = limit
		newWidth = int((int64(width)*int64(newHeight) + int64(height)/2) / int64(height))
	}
	if newWidth < 1 {
		newWidth = 1
	}
	if newHeight < 1 {
		newHeight = 1
	}
	dst := image.NewNRGBA(image.Rect(0, 0, newWidth, newHeight))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, bounds, draw.Src, nil)
	return dst
}

func encodeImage(img image.Image) ([]byte, string, error) {
	if hasTransparency(img) {
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			return nil, "", err
		}
		return buf.Bytes(), world.ImagePNG, nil
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: imageJPEGQuality}); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), world.ImageJPEG, nil
}

func hasTransparency(img image.Image) bool {
	if opaque, ok := img.(interface{ Opaque() bool }); ok {
		return !opaque.Opaque()
	}
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if _, _, _, alpha := img.At(x, y).RGBA(); alpha != 0xFFFF {
				return true
			}
		}
	}
	return false
}

func orientImage(src image.Image, orientation int) image.Image {
	bounds := src.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	dstWidth, dstHeight := width, height
	if orientation >= 5 && orientation <= 8 {
		dstWidth, dstHeight = height, width
	}
	dst := image.NewNRGBA(image.Rect(0, 0, dstWidth, dstHeight))
	for y := range height {
		for x := range width {
			pixel := src.At(bounds.Min.X+x, bounds.Min.Y+y)
			var dx, dy int
			switch orientation {
			case 2:
				dx, dy = width-1-x, y
			case 3:
				dx, dy = width-1-x, height-1-y
			case 4:
				dx, dy = x, height-1-y
			case 5:
				dx, dy = y, x
			case 6:
				dx, dy = height-1-y, x
			case 7:
				dx, dy = height-1-y, width-1-x
			case 8:
				dx, dy = y, width-1-x
			default:
				dx, dy = x, y
			}
			dst.Set(dx, dy, pixel)
		}
	}
	return dst
}
