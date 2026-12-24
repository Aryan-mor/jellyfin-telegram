// Package mirrorindex is the list of files that a mirror channel holds, posted in that channel.
// A reader takes only message numbers from it, and reads each of those posts itself.
package mirrorindex

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/Aryan-mor/kino/internal/sign"
)

const (
	// Name is the file name of an index.
	Name = "kino-index.json.gz"
	// Tag is in the caption of an index, so that a reader finds it by searching the channel.
	Tag = "#kinoindex"
	// MaxPacked is the largest index a reader downloads.
	MaxPacked = 8 << 20

	maxUnpacked = 64 << 20
	version     = 1
)

// ErrInvalid means a file is not an index of this channel, or was changed after it was signed.
var ErrInvalid = errors.New("not a valid index of this channel")

// Entry is one video or subtitle file of the channel.
type Entry struct {
	Message int   `json:"m"`
	Doc     int64 `json:"d"`
	Size    int64 `json:"s"`
	// Video is the message of the video that a subtitle file answers, or zero.
	Video int `json:"r,omitempty"`
}

// Index lists every file from the first message of the channel up to Top.
type Index struct {
	Version int     `json:"v"`
	Top     int     `json:"top"`
	Entries []Entry `json:"files"`
}

// New makes an index of the entries, in any order, of a channel read up to top.
func New(top int, entries []Entry) Index {
	entries = slices.Clone(entries)
	slices.SortFunc(entries, func(a, b Entry) int { return a.Message - b.Message })
	return Index{Version: version, Top: top, Entries: entries}
}

// Hash names what the index lists. Two equal channels give the same one.
func (i Index) Hash() (string, error) {
	raw, err := json.Marshal(i)
	return hashOf(raw), err
}

// Seal packs the index of channelID and signs it. The caption goes on the same message.
func Seal(key *sign.Key, channelID int64, index Index) (data []byte, caption string, err error) {
	raw, err := json.Marshal(index)
	if err != nil {
		return nil, "", err
	}
	var packed bytes.Buffer
	z := gzip.NewWriter(&packed)
	_, werr := z.Write(raw)
	if err := errors.Join(werr, z.Close()); err != nil {
		return nil, "", err
	}
	caption = fmt.Sprintf("Kino index of this channel, %d files. Kino reads it to list them faster.\n%s\n%s",
		len(index.Entries), key.SignIndex(channelID, hashOf(packed.Bytes())), Tag)
	return packed.Bytes(), caption, nil
}

// Open reads an index that was posted as message postedAs of channelID.
func Open(data []byte, caption string, channelID int64, postedAs int) (Index, error) {
	if len(data) > MaxPacked || !sign.VerifyIndexCaption(caption, channelID, hashOf(data)) {
		return Index{}, ErrInvalid
	}
	z, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return Index{}, fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	var index Index
	if err := json.NewDecoder(io.LimitReader(z, maxUnpacked)).Decode(&index); err != nil {
		return Index{}, fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	// Everything it lists was there before the index was posted.
	if index.Version != version || index.Top <= 0 || index.Top >= postedAs {
		return Index{}, ErrInvalid
	}
	return New(index.Top, index.Entries), nil
}

func hashOf(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
