// Package testimages builds test image bytes with no metadata, so the image check leaves them as they are.
package testimages

import (
	"bytes"
	"encoding/base64"
	"hash/fnv"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
)

func pattern(tag string) *image.NRGBA {
	h := fnv.New32a()
	_, _ = h.Write([]byte(tag))
	seed := h.Sum32()
	img := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	for y := range 8 {
		for x := range 8 {
			img.SetNRGBA(x, y, color.NRGBA{
				R: uint8(seed>>uint((x+y)%4*8)) ^ uint8(x*24),
				G: uint8(seed>>uint((x+y)%4*8+4)) ^ uint8(y*24),
				B: uint8(seed>>8) ^ uint8((x*y)*8),
				A: 0xFF,
			})
		}
	}
	return img
}

func PNG(tag string) []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, pattern(tag)); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

// Noisy pixels keep the encoded bytes large enough to reach a storage cap after the image check.
func PNGNoise(tag string, width, height int) []byte {
	h := fnv.New32a()
	_, _ = h.Write([]byte(tag))
	state := h.Sum32() | 1
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for i := 0; i < len(img.Pix); i += 4 {
		state ^= state << 13
		state ^= state >> 17
		state ^= state << 5
		img.Pix[i] = byte(state)
		img.Pix[i+1] = byte(state >> 8)
		img.Pix[i+2] = byte(state >> 16)
		img.Pix[i+3] = 0xFF
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

func JPEG(tag string) []byte {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, pattern(tag), &jpeg.Options{Quality: 90}); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

func WebP(tag string) []byte {
	h := fnv.New32a()
	_, _ = h.Write([]byte(tag))
	data, err := base64.StdEncoding.DecodeString(webpVariants[int(h.Sum32())%len(webpVariants)])
	if err != nil {
		panic(err)
	}
	return data
}

var webpVariants = []string{
	"UklGRhgAAABXRUJQVlA4TAwAAAAvAUAAAIj5H8D+BzA=",
	"UklGRhwAAABXRUJQVlA4TBAAAAAvAUAAALiC0T3W7wbY/0hi",
	"UklGRhwAAABXRUJQVlA4TBAAAAAvAUAAADgF43muD8jd/2gr",
	"UklGRhwAAABXRUJQVlA4TBAAAAAvAUAAALiH9LWGrwTY/0hi",
	"UklGRhwAAABXRUJQVlA4TBAAAAAvAUAAADgGyvFeD4jb/yA5",
	"UklGRh4AAABXRUJQVlA4TBEAAAAvAUAAAMVlvI6Tdifk/kdbAQA=",
	"UklGRhwAAABXRUJQVlA4TBAAAAAvAUAAADgP6Q9pD0jZ//gP",
	"UklGRhwAAABXRUJQVlA4TBAAAAAvAUAAALiR+uekLwDY/9hG",
}
