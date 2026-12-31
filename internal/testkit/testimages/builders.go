package testimages

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
)

func InsertPNGChunk(base []byte, before, chunkType string, data []byte) []byte {
	offset := bytes.Index(base, []byte(before))
	if offset >= 0 {
		offset -= 4
	} else {
		offset = bytes.LastIndex(base, []byte("IEND")) - 4
	}
	if offset < 0 {
		panic("InsertPNGChunk: no insertion point")
	}
	chunk := make([]byte, 0, 12+len(data))
	chunk = binary.BigEndian.AppendUint32(chunk, uint32(len(data)))
	chunk = append(chunk, chunkType...)
	chunk = append(chunk, data...)
	chunk = binary.BigEndian.AppendUint32(chunk, crc32.ChecksumIEEE(chunk[4:]))
	out := make([]byte, 0, len(base)+len(chunk))
	out = append(out, base[:offset]...)
	out = append(out, chunk...)
	out = append(out, base[offset:]...)
	return out
}

func AddJPEGSegment(base []byte, marker byte, payload []byte) []byte {
	segment := []byte{0xFF, marker}
	segment = binary.BigEndian.AppendUint16(segment, uint16(len(payload)+2))
	segment = append(segment, payload...)
	out := make([]byte, 0, len(base)+len(segment))
	out = append(out, base[:2]...)
	out = append(out, segment...)
	out = append(out, base[2:]...)
	return out
}

func AddWebPChunk(data []byte, id string, payload []byte) []byte {
	out := append([]byte(nil), data...)
	out = append(out, id...)
	out = binary.LittleEndian.AppendUint32(out, uint32(len(payload)))
	out = append(out, payload...)
	if len(payload)%2 == 1 {
		out = append(out, 0)
	}
	binary.LittleEndian.PutUint32(out[4:8], uint32(len(out)-8))
	return out
}

func TIFFOrientation(orientation uint16) []byte {
	tiff := []byte{'I', 'I', 42, 0, 8, 0, 0, 0}
	tiff = binary.LittleEndian.AppendUint16(tiff, 1)
	tiff = binary.LittleEndian.AppendUint16(tiff, 0x0112)
	tiff = binary.LittleEndian.AppendUint16(tiff, 3)
	tiff = binary.LittleEndian.AppendUint32(tiff, 1)
	tiff = binary.LittleEndian.AppendUint16(tiff, orientation)
	tiff = append(tiff, 0, 0)
	tiff = binary.LittleEndian.AppendUint32(tiff, 0)
	return tiff
}

func ExifWithGPSAndOrientation(orientation uint16) []byte {
	tiff := []byte{'I', 'I', 42, 0, 8, 0, 0, 0}
	gpsOffset := uint32(8 + 2 + 2*12 + 4)
	tiff = binary.LittleEndian.AppendUint16(tiff, 2)
	tiff = binary.LittleEndian.AppendUint16(tiff, 0x0112)
	tiff = binary.LittleEndian.AppendUint16(tiff, 3)
	tiff = binary.LittleEndian.AppendUint32(tiff, 1)
	tiff = binary.LittleEndian.AppendUint16(tiff, orientation)
	tiff = append(tiff, 0, 0)
	tiff = binary.LittleEndian.AppendUint16(tiff, 0x8825)
	tiff = binary.LittleEndian.AppendUint16(tiff, 4)
	tiff = binary.LittleEndian.AppendUint32(tiff, 1)
	tiff = binary.LittleEndian.AppendUint32(tiff, gpsOffset)
	tiff = binary.LittleEndian.AppendUint32(tiff, 0)
	gps := []byte("GPS-SECRET\x00")
	gpsDataOffset := gpsOffset + 2 + 12 + 4
	tiff = binary.LittleEndian.AppendUint16(tiff, 1)
	tiff = binary.LittleEndian.AppendUint16(tiff, 0x0001)
	tiff = binary.LittleEndian.AppendUint16(tiff, 2)
	tiff = binary.LittleEndian.AppendUint32(tiff, uint32(len(gps)))
	tiff = binary.LittleEndian.AppendUint32(tiff, gpsDataOffset)
	tiff = binary.LittleEndian.AppendUint32(tiff, 0)
	tiff = append(tiff, gps...)
	return tiff
}

func FakePNGHeader(width, height uint32) []byte {
	data := make([]byte, 13)
	binary.BigEndian.PutUint32(data[0:4], width)
	binary.BigEndian.PutUint32(data[4:8], height)
	data[8] = 8
	data[9] = 2
	out := append([]byte(nil), []byte("\x89PNG\r\n\x1a\n")...)
	out = append(out, 0, 0, 0, 13)
	out = append(out, "IHDR"...)
	out = append(out, data...)
	out = binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(out[12:]))
	return out
}
