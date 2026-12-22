package subsonic

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/http"
	"slices"
)

const subsonicNamespace = "http://subsonic.org/restapi"

type wireWriter struct {
	http.ResponseWriter
	format string
}

func (w wireWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// Every implemented envelope has an explicit group of ordered XML child
// elements. The remaining fields in these payloads are scalar attributes.
// In particular, a genre and a lyrics line have mixed attributes and text.
var xmlChildren = map[string][]string{
	"subsonic-response": {
		"error", "musicFolders", "artists", "indexes", "artist", "directory",
		"albumList", "albumList2", "album", "song", "genres", "songsByGenre",
		"randomSongs", "searchResult", "searchResult2", "searchResult3",
		"playlists", "playlist", "starred", "starred2", "scanStatus",
		"nowPlaying", "playQueue", "openSubsonicExtensions",
		"podcasts", "newestPodcasts", "lyricsList",
	},
	"musicFolders":           {"musicFolder"},
	"artists":                {"index"},
	"indexes":                {"index", "child"},
	"index":                  {"artist"},
	"artist":                 {"album"},
	"directory":              {"child"},
	"albumList":              {"album"},
	"albumList2":             {"album"},
	"album":                  {"song"},
	"genres":                 {"genre"},
	"songsByGenre":           {"song"},
	"randomSongs":            {"song"},
	"searchResult":           {"match", "artist", "album", "song"},
	"searchResult2":          {"artist", "album", "song"},
	"searchResult3":          {"artist", "album", "song"},
	"playlists":              {"playlist"},
	"playlist":               {"entry", "allowedUser"},
	"starred":                {"artist", "album", "song"},
	"starred2":               {"artist", "album", "song"},
	"nowPlaying":             {"entry"},
	"playQueue":              {"entry"},
	"openSubsonicExtensions": {"versions"},
	"podcasts":               {"channel"},
	"channel":                {"episode"},
	"newestPodcasts":         {"episode"},
	"lyricsList":             {"structuredLyrics"},
	"structuredLyrics":       {"line"},
}

func (h *Handler) writeEnvelope(w http.ResponseWriter, body map[string]any) {
	w.Header().Set("Cache-Control", "no-store")
	if writer, ok := w.(wireWriter); ok && writer.format == "json" {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]any{"subsonic-response": body})
		return
	}
	var out bytes.Buffer
	out.WriteString(xml.Header)
	enc := xml.NewEncoder(&out)
	if err := writeXMLNode(enc, "subsonic-response", body); err != nil {
		http.Error(w, "Could not encode Subsonic response", http.StatusInternalServerError)
		return
	}
	if err := enc.Flush(); err != nil {
		http.Error(w, "Could not encode Subsonic response", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	_, _ = w.Write(out.Bytes())
}

func writeXMLNode(enc *xml.Encoder, name string, body map[string]any) error {
	start := xml.StartElement{Name: xml.Name{Local: name}}
	if name == "subsonic-response" {
		start.Name.Space = subsonicNamespace
	}
	keys := make([]string, 0, len(body))
	for field := range body {
		keys = append(keys, field)
	}
	slices.Sort(keys)
	var content string
	for _, field := range keys {
		value := body[field]
		if value == nil || slices.Contains(xmlChildren[name], field) {
			continue
		}
		if field == "value" && (name == "genre" || name == "line") {
			content, _ = value.(string)
			continue
		}
		switch value.(type) {
		case string, int, int64, uint, uint64, bool, float64:
			start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: field}, Value: fmt.Sprint(value)})
		default:
			return fmt.Errorf("unsupported XML field %s.%s", name, field)
		}
	}
	if err := enc.EncodeToken(start); err != nil {
		return err
	}
	if content != "" {
		if err := enc.EncodeToken(xml.CharData(content)); err != nil {
			return err
		}
	}
	for _, child := range xmlChildren[name] {
		switch value := body[child].(type) {
		case nil:
		case map[string]any:
			if err := writeXMLNode(enc, child, value); err != nil {
				return err
			}
		case []map[string]any:
			for _, row := range value {
				if err := writeXMLNode(enc, child, row); err != nil {
					return err
				}
			}
		case []int:
			for _, item := range value {
				if err := enc.EncodeElement(item, xml.StartElement{Name: xml.Name{Local: child}}); err != nil {
					return err
				}
			}
		case []string:
			for _, item := range value {
				if err := enc.EncodeElement(item, xml.StartElement{Name: xml.Name{Local: child}}); err != nil {
					return err
				}
			}
		default:
			return fmt.Errorf("unsupported XML child %s.%s", name, child)
		}
	}
	return enc.EncodeToken(start.End())
}
