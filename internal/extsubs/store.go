// Package extsubs keeps the subtitles a player can load beside a video: files posted in the
// channel, the archives of embedded tracks, and subtitles found online. Everything is kept on disk,
// so a subtitle is fetched from Telegram once.
package extsubs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/Aryan-mor/kino/internal/lang"
	"github.com/Aryan-mor/kino/internal/media"
	"github.com/Aryan-mor/kino/internal/naming"
	"github.com/Aryan-mor/kino/internal/subarchive"
	"github.com/Aryan-mor/kino/internal/subtitles"
)

const (
	// downloadTimeout bounds how long a player waits for a subtitle that is not on disk yet.
	downloadTimeout = 20 * time.Second
	// maxAttachment is the largest channel file read for its subtitles. Archives with picture
	// subtitles can be bigger, and those cannot be served as text anyway.
	maxAttachment = 32 << 20

	probeFile    = "probe.json"
	chaptersFile = "chapters.json"
	resolvedFile = "resolved.json"
	indexFile    = "index.json"
)

// Attachments lists the subtitle files of the channel.
type Attachments interface {
	Attachments(ctx context.Context) ([]media.Attachment, error)
}

// Downloader reads one small file from the channel.
type Downloader interface {
	Download(ctx context.Context, messageID int, docID, size int64) ([]byte, error)
}

// Track is one subtitle of a video.
type Track struct {
	Language string `json:"language,omitempty"` // normalized code, empty when unknown
	Title    string `json:"title,omitempty"`
	Format   string `json:"format"` // see Format
	File     string `json:"file"`   // name inside its folder
	dir      string
}

// Store finds and keeps subtitles below Dir.
type Store struct {
	Dir     string
	Catalog Attachments
	Channel Downloader
	// ChannelID is the channel both of them read. A video of another channel has no files there, but
	// can have the message id one of them replies to.
	ChannelID int64
	// Language is the preferred language. It decides how a file that is not Unicode is decoded.
	Language string
	Log      *slog.Logger

	flight singleflight.Group
}

// List returns the subtitles of a video in a stable order: the resolved one, then channel files
// from oldest to newest. A channel file that cannot be read is left out and tried again next time.
func (s *Store) List(ctx context.Context, f media.File) ([]Track, error) {
	out, err := readTracks(s.folder(f), resolvedFile)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	if f.ChannelID != s.ChannelID {
		return out, nil
	}
	all, err := s.Catalog.Attachments(ctx)
	if err != nil {
		return nil, err
	}
	for _, a := range s.owned(all, f) {
		tracks, err := s.attachment(ctx, f, a)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			s.Log.Warn("cannot read a subtitle from the channel", "message", a.MessageID, "err", err)
			continue
		}
		out = append(out, tracks...)
	}
	return out, nil
}

// Read returns the text of a track in its own format.
func (s *Store) Read(t Track) (string, error) {
	raw, err := os.ReadFile(filepath.Join(t.dir, t.File))
	return string(raw), err
}

// SaveResolved keeps the subtitle the resolver chose for a video, replacing an earlier one.
func (s *Store) SaveResolved(f media.File, language, format, text string) error {
	kind := Format(format)
	if kind == "" {
		return ErrFormat
	}
	track := Track{Language: language, Format: kind, File: "resolved." + kind}
	return writeTracks(s.folder(f), resolvedFile, []Track{track}, []string{text})
}

// SaveProbe keeps the audio and subtitle tracks found inside a video.
func (s *Store) SaveProbe(f media.File, info subtitles.Inspection) error {
	return writeJSONFile(s.folder(f), probeFile, info)
}

// Probe returns what SaveProbe kept. ok is false for a video that was never inspected.
func (s *Store) Probe(f media.File) (info subtitles.Inspection, ok bool) {
	raw, err := os.ReadFile(filepath.Join(s.folder(f), probeFile))
	if err != nil {
		return info, false
	}
	return info, json.Unmarshal(raw, &info) == nil
}

// SaveChapters keeps the chapters of a video, also when it has none, so they are read once.
func (s *Store) SaveChapters(f media.File, chapters []subtitles.Chapter) error {
	return writeJSONFile(s.folder(f), chaptersFile, chapters)
}

// Chapters returns what SaveChapters kept. ok is false for a video whose chapters were never read.
func (s *Store) Chapters(f media.File) (chapters []subtitles.Chapter, ok bool) {
	raw, err := os.ReadFile(filepath.Join(s.folder(f), chaptersFile))
	if err != nil {
		return nil, false
	}
	return chapters, json.Unmarshal(raw, &chapters) == nil
}

// folder is keyed by the document, so a replaced video never shows the subtitles of the old one.
func (s *Store) folder(f media.File) string {
	return filepath.Join(s.Dir, strconv.FormatInt(f.DocID, 10))
}

// owned picks the channel files of a video. A newer archive takes the place of an older one.
func (s *Store) owned(all []media.Attachment, f media.File) []media.Attachment {
	var out []media.Attachment
	archive := -1
	for _, a := range all {
		if a.DocID == 0 || a.Size > maxAttachment || !s.owns(a, f) {
			continue
		}
		if subarchive.IsArchiveName(a.FileName) {
			if archive >= 0 {
				out[archive] = a
				continue
			}
			archive = len(out)
		}
		out = append(out, a)
	}
	return out
}

func (s *Store) owns(a media.Attachment, f media.File) bool {
	if subarchive.IsArchiveName(a.FileName) {
		_, doc, ok := subarchive.ParseName(a.FileName)
		return ok && doc == f.DocID
	}
	return subarchive.Belongs(a, f.MessageID, &f)
}

func (s *Store) attachment(ctx context.Context, f media.File, a media.Attachment) ([]Track, error) {
	dir := filepath.Join(s.folder(f), "a"+strconv.FormatInt(a.DocID, 10))
	tracks, err := readTracks(dir, indexFile)
	if err == nil {
		return tracks, nil
	}
	// The download goes on when the player that asked gives up, so the next request finds it.
	done := s.flight.DoChan(dir, func() (any, error) {
		dctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), downloadTimeout)
		defer cancel()
		data, err := s.Channel.Download(dctx, a.MessageID, a.DocID, a.Size)
		if err != nil {
			return nil, err
		}
		tracks, texts, err := s.unpack(f, a, data)
		if err != nil {
			return nil, err
		}
		return nil, writeTracks(dir, indexFile, tracks, texts)
	})
	select {
	case res := <-done:
		if res.Err != nil {
			return nil, res.Err
		}
		return readTracks(dir, indexFile)
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// unpack reads the text subtitles of one channel file. Names inside it are never used as paths.
func (s *Store) unpack(f media.File, a media.Attachment, data []byte) (tracks []Track, texts []string, err error) {
	add := func(language, title, ext, text string) {
		format := Format(ext)
		if format == "" || strings.TrimSpace(text) == "" {
			return
		}
		tracks = append(tracks, Track{
			Language: language, Title: title, Format: format, File: fmt.Sprintf("%d.%s", len(tracks), format),
		})
		texts = append(texts, text)
	}
	if subarchive.IsArchiveName(a.FileName) {
		entries, err := subarchive.Read(data)
		if err != nil {
			return nil, nil, err
		}
		inside, _ := s.Probe(f)
		for _, e := range entries {
			if e.Empty() || e.Untimed() {
				continue
			}
			language := lang.Normalize(e.Language)
			add(language, embeddedTitle(inside.Tracks, e.Position, language), e.Ext, string(e.Data))
		}
		return tracks, texts, nil
	}
	files := []subtitles.SubFile{subtitles.DecodeFile(a.FileName, data, s.Language)}
	if strings.EqualFold(path.Ext(a.FileName), ".zip") {
		if files, err = subtitles.ExtractSubs(data, s.Language); err != nil {
			return nil, nil, err
		}
	}
	for _, file := range files {
		if !sameEpisode(f, file.Name) {
			continue
		}
		add(s.languageOf(file), strings.TrimSuffix(path.Base(file.Name), path.Ext(file.Name)), file.Ext, file.Text)
	}
	return tracks, texts, nil
}

// embeddedTitle names an archived track. The same track is also listed inside the video, for players
// that can show it there.
func embeddedTitle(inside []subtitles.Track, position int, language string) string {
	name := ""
	for _, t := range inside {
		if t.Index == position {
			name = t.Title
		}
	}
	if name == "" && language != "" {
		name = strings.ToUpper(lang.ISO3(language))
	}
	return strings.TrimSpace(name + " (from the video)")
}

// sameEpisode leaves out the other episodes of a season pack.
func sameEpisode(f media.File, name string) bool {
	video, sub := naming.Parse(f.FileName, f.Caption), naming.Parse(path.Base(name), "")
	return !video.Episode || !sub.Episode || (video.Season == sub.Season && video.Number == sub.Number)
}

// languageOf reads a code such as the "fa" of film.fa.srt, then looks at the text itself.
func (s *Store) languageOf(file subtitles.SubFile) string {
	stem := strings.TrimSuffix(file.Name, path.Ext(file.Name))
	if tag := strings.TrimPrefix(path.Ext(stem), "."); len(tag) == 2 || len(tag) == 3 {
		if code := lang.Normalize(tag); code != "" {
			return code
		}
	}
	for _, code := range []string{s.Language, "en"} {
		if code != "" && lang.IsLanguage(code, file.Text) {
			return code
		}
	}
	return ""
}

func readTracks(dir, index string) ([]Track, error) {
	raw, err := os.ReadFile(filepath.Join(dir, index))
	if err != nil {
		return nil, err
	}
	var tracks []Track
	if err := json.Unmarshal(raw, &tracks); err != nil {
		return nil, err
	}
	for i := range tracks {
		tracks[i].dir = dir
	}
	return tracks, nil
}

// writeTracks writes the index last, so a half-written folder is not taken for a finished one.
func writeTracks(dir, index string, tracks []Track, texts []string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	for i, t := range tracks {
		if err := os.WriteFile(filepath.Join(dir, t.File), []byte(texts[i]), 0o600); err != nil {
			return err
		}
	}
	return writeJSONFile(dir, index, tracks)
}

func writeJSONFile(dir, name string, v any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp := filepath.Join(dir, name+".tmp")
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, name))
}
