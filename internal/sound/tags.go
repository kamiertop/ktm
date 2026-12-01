package sound

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"io"
	"strconv"
	"strings"
	"unicode/utf16"
)

const maxTagBytes = 16 << 20

type TrackMetadata struct {
	Title, Artist, Album, AlbumArtist string
	Disc, Track                       int
}

type TrackTags struct {
	TrackMetadata
	Cover []byte
}

type tagReader struct {
	TrackTags
	readCover bool
}

// ReadTags reads cover art and display metadata without decoding audio.
func ReadTags(path string) TrackTags {
	return readTags(path, true)
}

// ReadMetadata reads text and track numbers without decoding embedded artwork.
func ReadMetadata(path string) TrackMetadata {
	return readTags(path, false).TrackMetadata
}

func readTags(path string, readCover bool) TrackTags {
	f, err := openLocalAudio(path)
	if err != nil {
		return TrackTags{}
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return TrackTags{}
	}
	tags := tagReader{readCover: readCover}
	var head [12]byte
	if _, err := f.ReadAt(head[:], 0); err != nil {
		return tags.TrackTags
	}
	if string(head[:3]) == "ID3" {
		size := int64(syncSafeSize(head[6:10]))
		readID3Frames(f, 0, info.Size(), head[:], &tags)
		if _, err := f.ReadAt(head[:], 10+size); err == nil && string(head[:4]) == "fLaC" {
			flacTags(io.NewSectionReader(f, 14+size, maxTagBytes), &tags)
		}
	} else {
		switch {
		case string(head[:4]) == "fLaC":
			flacTags(io.NewSectionReader(f, 4, maxTagBytes), &tags)
		case string(head[:4]) == "OggS":
			oggTags(io.NewSectionReader(f, 0, maxTagBytes), &tags)
		case string(head[4:8]) == "ftyp":
			mp4Tags(f, 0, info.Size(), 0, "", &tags)
			if tags.Artist == "" {
				tags.Artist = tags.AlbumArtist
			}
		case string(head[:4]) == "RIFF" && string(head[8:12]) == "WAVE":
			waveTags(f, info.Size(), &tags)
		}
	}
	if (tags.Title == "" || tags.Artist == "" || tags.Album == "" || tags.Track == 0) && info.Size() >= 128 {
		var tail [128]byte
		if _, err := f.ReadAt(tail[:], info.Size()-128); err == nil && string(tail[:3]) == "TAG" {
			if tags.Title == "" {
				tags.Title = tagText(append([]byte{0}, tail[3:33]...))
			}
			if tags.Artist == "" {
				tags.Artist = tagText(append([]byte{0}, tail[33:63]...))
			}
			if tags.Album == "" {
				tags.Album = tagText(append([]byte{0}, tail[63:93]...))
			}
			if tags.Track == 0 && tail[125] == 0 {
				tags.Track = int(tail[126])
			}
		}
	}
	tags.Title = strings.ToValidUTF8(tags.Title, "\uFFFD")
	tags.Artist = strings.ToValidUTF8(tags.Artist, "\uFFFD")
	tags.Album = strings.ToValidUTF8(tags.Album, "\uFFFD")
	tags.AlbumArtist = strings.ToValidUTF8(tags.AlbumArtist, "\uFFFD")
	return tags.TrackTags
}

func tagNumber(value string) int {
	number, _, _ := strings.Cut(value, "/")
	n, err := strconv.ParseUint(strings.TrimSpace(number), 10, 16)
	if err != nil {
		return 0
	}
	return int(n)
}

func syncSafeSize(p []byte) uint32 {
	return uint32(p[0]&127)<<21 | uint32(p[1]&127)<<14 | uint32(p[2]&127)<<7 | uint32(p[3]&127)
}

func readID3Frames(r io.ReaderAt, start, end int64, head []byte, tags *tagReader) {
	if string(head[:3]) == "ID3" && head[3] >= 3 && head[3] <= 4 && head[5]&0xc0 == 0 {
		size := int64(syncSafeSize(head[6:10]))
		id3Tags(io.NewSectionReader(r, start+10, min(size, end-start-10, maxTagBytes)), head[3], tags)
	}
}

func tagText(data []byte) string {
	if len(data) < 2 {
		return ""
	}
	enc, data := data[0], data[1:]
	var text string
	switch enc {
	case 0: // ISO-8859-1
		characters := make([]rune, len(data))
		for i, b := range data {
			characters[i] = rune(b)
		}
		text = string(characters)
	case 1, 2:
		var order binary.ByteOrder = binary.BigEndian
		if enc == 1 && len(data) >= 2 {
			switch binary.BigEndian.Uint16(data) {
			case 0xfffe:
				order, data = binary.LittleEndian, data[2:]
			case 0xfeff:
				data = data[2:]
			}
		}
		words := make([]uint16, len(data)/2)
		for i := range words {
			words[i] = order.Uint16(data[i*2:])
		}
		text = string(utf16.Decode(words))
	case 3:
		text = strings.ToValidUTF8(string(data), "\uFFFD")
	}
	text, _, _ = strings.Cut(text, "\x00")
	return strings.TrimSpace(text)
}

func id3Tags(r io.Reader, version byte, tags *tagReader) {
	var frame [10]byte
	var front bool
	for {
		if _, err := io.ReadFull(r, frame[:]); err != nil || frame[0] == 0 {
			return
		}
		size := binary.BigEndian.Uint32(frame[4:8])
		if version == 4 {
			size = syncSafeSize(frame[4:8])
		}
		if size == 0 || size > maxTagBytes {
			return
		}
		kind := string(frame[:4])
		isText := false
		switch kind {
		case "TIT2", "TPE1", "TALB", "TPE2", "TPOS", "TRCK":
			isText = size <= 16<<10
		}
		isCover := tags.readCover && kind == "APIC"
		if frame[9] != 0 || (!isText && !isCover) {
			if _, err := io.CopyN(io.Discard, r, int64(size)); err != nil {
				return
			}
			continue
		}
		data := make([]byte, size)
		if _, err := io.ReadFull(r, data); err != nil {
			return
		}
		switch kind {
		case "TIT2":
			tags.Title = tagText(data)
		case "TPE1":
			tags.Artist = tagText(data)
		case "TALB":
			tags.Album = tagText(data)
		case "TPE2":
			tags.AlbumArtist = tagText(data)
		case "TPOS":
			tags.Disc = tagNumber(tagText(data))
		case "TRCK":
			tags.Track = tagNumber(tagText(data))
		case "APIC":
			if len(data) < 4 {
				continue
			}
			mimeEnd := bytes.IndexByte(data[1:], 0) + 1
			if mimeEnd <= 1 || mimeEnd+2 >= len(data) {
				continue
			}
			isFront := data[mimeEnd+1] == 3
			enc, picture := data[0], data[mimeEnd+2:]
			if enc == 1 || enc == 2 {
				for len(picture) >= 2 {
					end := picture[0] == 0 && picture[1] == 0
					picture = picture[2:]
					if end {
						break
					}
				}
			} else {
				_, picture, _ = bytes.Cut(picture, []byte{0})
			}
			if len(picture) > 0 && (len(tags.Cover) == 0 || (isFront && !front)) {
				tags.Cover, front = picture, isFront
			}
		}
	}
}

func flacTags(r io.Reader, tags *tagReader) {
	var header [4]byte
	for range 128 {
		if _, err := io.ReadFull(r, header[:]); err != nil {
			return
		}
		size := int64(header[1])<<16 | int64(header[2])<<8 | int64(header[3])
		kind := header[0] & 127
		if kind == 4 || (kind == 6 && tags.readCover) {
			data := make([]byte, size)
			if _, err := io.ReadFull(r, data); err != nil {
				return
			}
			if kind == 4 {
				vorbisTags(data, tags)
			} else if cover := flacPicture(data); len(cover) > 0 && (len(tags.Cover) == 0 || binary.BigEndian.Uint32(data) == 3) {
				tags.Cover = cover
			}
		} else if _, err := io.CopyN(io.Discard, r, size); err != nil {
			return
		}
		if header[0]&128 != 0 {
			return
		}
	}
}

func flacPicture(data []byte) []byte {
	if len(data) < 4 {
		return nil
	}
	data = data[4:]
	for range 2 { // MIME type and description
		if len(data) < 4 {
			return nil
		}
		n := int64(binary.BigEndian.Uint32(data))
		if n > int64(len(data)-4) {
			return nil
		}
		data = data[4+n:]
	}
	if len(data) < 20 {
		return nil
	}
	n := int64(binary.BigEndian.Uint32(data[16:20]))
	if n > int64(len(data)-20) {
		return nil
	}
	return data[20 : 20+n]
}

func vorbisTags(data []byte, tags *tagReader) {
	get := func() []byte {
		if len(data) < 4 {
			return nil
		}
		n := int64(binary.LittleEndian.Uint32(data))
		if n > int64(len(data)-4) {
			return nil
		}
		field := data[4 : 4+n]
		data = data[4+n:]
		return field
	}
	if get() == nil || len(data) < 4 {
		return
	}
	count := binary.LittleEndian.Uint32(data)
	data = data[4:]
	for range count {
		field := get()
		if field == nil {
			return
		}
		key, value, _ := bytes.Cut(field, []byte{'='})
		switch strings.ToUpper(string(key)) {
		case "TITLE":
			if len(value) <= 16<<10 {
				tags.Title = strings.TrimSpace(string(value))
			}
		case "ARTIST":
			if len(value) <= 16<<10 {
				tags.Artist = strings.TrimSpace(string(value))
			}
		case "ALBUM", "ALBUMARTIST", "ALBUM ARTIST", "ALBUM_ARTIST", "DISCNUMBER", "TRACKNUMBER":
			if len(value) <= 16<<10 {
				text := strings.TrimSpace(string(value))
				switch strings.ToUpper(string(key)) {
				case "ALBUM":
					tags.Album = text
				case "ALBUMARTIST", "ALBUM ARTIST", "ALBUM_ARTIST":
					tags.AlbumArtist = text
				case "DISCNUMBER":
					tags.Disc = tagNumber(text)
				case "TRACKNUMBER":
					tags.Track = tagNumber(text)
				}
			}
		case "METADATA_BLOCK_PICTURE":
			if tags.readCover && len(tags.Cover) == 0 {
				if picture, err := base64.StdEncoding.DecodeString(string(value)); err == nil {
					tags.Cover = flacPicture(picture)
				}
			}
		}
	}
}

func oggTags(r io.Reader, tags *tagReader) {
	var packet []byte
	var page [27]byte
	var table [255]byte
	for range 512 {
		if _, err := io.ReadFull(r, page[:]); err != nil || string(page[:4]) != "OggS" {
			return
		}
		lacing := table[:page[26]]
		if _, err := io.ReadFull(r, lacing); err != nil {
			return
		}
		for _, length := range lacing {
			start := len(packet)
			packet = append(packet, make([]byte, length)...)
			if _, err := io.ReadFull(r, packet[start:]); err != nil {
				return
			}
			if length < 255 {
				if comments, ok := bytes.CutPrefix(packet, []byte("\x03vorbis")); ok {
					vorbisTags(comments, tags)
					return
				}
				packet = packet[:0]
			}
		}
	}
}

// mp4Tags follows metadata boxes, skipping the audio data by offset.
func mp4Tags(r io.ReaderAt, start, end int64, depth int, field string, tags *tagReader) {
	if depth >= 7 {
		return
	}
	for range 256 {
		if end-start < 8 {
			return
		}
		var header [8]byte
		if _, err := r.ReadAt(header[:], start); err != nil {
			return
		}
		size, body := uint64(binary.BigEndian.Uint32(header[:4])), start+8
		if size == 0 {
			size = uint64(end - start)
		} else if size == 1 {
			var extended [8]byte
			if end-body < int64(len(extended)) {
				return
			}
			if _, err := r.ReadAt(extended[:], body); err != nil {
				return
			}
			size = binary.BigEndian.Uint64(extended[:])
			body += 8
		}
		if size < uint64(body-start) || size > uint64(end-start) {
			return
		}
		limit := start + int64(size)
		kind := string(header[4:])
		switch kind {
		case "moov", "udta", "ilst", "meta":
			if kind == "meta" {
				body += 4
			}
			mp4Tags(r, body, limit, depth+1, "", tags)
		case "\xa9nam", "\xa9ART", "\xa9alb", "aART", "disk", "trkn":
			mp4Tags(r, body, limit, depth+1, kind, tags)
		case "covr":
			if tags.readCover {
				mp4Tags(r, body, limit, depth+1, kind, tags)
			}
		case "data":
			n := limit - body - 8 // data type and locale
			if field != "" && n > 0 && (n <= 16<<10 || (field == "covr" && n <= maxTagBytes)) {
				value := make([]byte, n)
				if _, err := r.ReadAt(value, body+8); err == nil {
					switch field {
					case "covr":
						if len(tags.Cover) == 0 {
							tags.Cover = value
						}
					case "\xa9nam":
						tags.Title = strings.TrimSpace(string(value))
					case "\xa9ART":
						tags.Artist = strings.TrimSpace(string(value))
					case "aART":
						tags.AlbumArtist = strings.TrimSpace(string(value))
					case "\xa9alb":
						tags.Album = strings.TrimSpace(string(value))
					case "disk", "trkn":
						if len(value) >= 4 {
							number := int(binary.BigEndian.Uint16(value[2:4]))
							if field == "disk" {
								tags.Disc = number
							} else {
								tags.Track = number
							}
						}
					}
				}
			}
		}
		start = limit
	}
}

func waveTags(r io.ReaderAt, end int64, tags *tagReader) {
	start := int64(12)
	embedded := tagReader{readCover: tags.readCover}
	for range 256 {
		if end-start < 8 {
			break
		}
		var h [8]byte
		if _, err := r.ReadAt(h[:], start); err != nil {
			break
		}
		size := int64(binary.LittleEndian.Uint32(h[4:]))
		body := start + 8
		if size > end-body {
			break
		}
		if size >= 10 && strings.EqualFold(string(h[:4]), "id3 ") {
			var head [10]byte
			if _, err := r.ReadAt(head[:], body); err == nil {
				readID3Frames(r, body, body+size, head[:], &embedded)
			}
		}
		if string(h[:4]) == "LIST" && size >= 4 && size <= 256<<10 {
			data := make([]byte, size)
			if _, err := r.ReadAt(data, body); err == nil && string(data[:4]) == "INFO" {
				for data = data[4:]; len(data) >= 8; {
					n := int64(binary.LittleEndian.Uint32(data[4:8]))
					if n+n%2 > int64(len(data)-8) {
						break
					}
					value := strings.TrimSpace(strings.TrimRight(string(data[8:8+n]), "\x00"))
					switch string(data[:4]) {
					case "INAM":
						tags.Title = value
					case "IART":
						tags.Artist = value
					case "IPRD":
						tags.Album = value
					case "ITRK", "IPRT":
						tags.Track = tagNumber(value)
					}
					data = data[8+n+n%2:]
				}
			}
		}
		start = body + size + size%2
	}
	if embedded.Title != "" {
		tags.Title = embedded.Title
	}
	if embedded.Artist != "" {
		tags.Artist = embedded.Artist
	}
	if embedded.Album != "" {
		tags.Album = embedded.Album
	}
	tags.AlbumArtist, tags.Disc = embedded.AlbumArtist, embedded.Disc
	if embedded.Track > 0 {
		tags.Track = embedded.Track
	}
	tags.Cover = embedded.Cover
}
