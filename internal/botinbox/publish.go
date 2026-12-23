package botinbox

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Aryan-mor/kino/internal/intake"
	"github.com/Aryan-mor/kino/internal/media"
	"github.com/Aryan-mor/kino/internal/naming"
)

// Item is a video with the title a person gave it.
type Item struct {
	BotID     int64
	MessageID int
	Video     media.File
	Title     string
	Year      int
	Ref       naming.Ref
	Home      bool
}

// Catalog remembers what was sent by hand and finds posts by document.
type Catalog interface {
	KeepDoc(ctx context.Context, docID int64) error
	PostOf(ctx context.Context, docID int64) (int, error)
	Get(ctx context.Context, messageID int) (media.File, error)
}

// Signer publishes a post in the shared library.
type Signer interface {
	Submit(ctx context.Context, docID int64, caption string, post func(ctx context.Context) (int, error)) (media.File, error)
	Retitle(ctx context.Context, messageID int, caption string) (media.File, error)
}

// Channel posts and edits in the library channel.
type Channel interface {
	PostPrivate(ctx context.Context, botID int64, messageID int, caption string) (int, error)
	EditCaption(ctx context.Context, botID int64, messageID int, caption string) error
	Messages(ctx context.Context, ids []int) ([]media.Message, error)
}

// Indexer puts one post in the library.
type Indexer interface {
	Add(ctx context.Context, f media.File) (media.File, error)
}

// Publisher puts a video from a private chat in the channel and in the library.
type Publisher struct {
	Catalog Catalog
	Channel Channel
	Indexer Indexer
	// Signer returns the shared library, or nil when the channel is a plain one.
	Signer func() Signer
	// Added runs after the library changed, so Jellyfin and the subtitle work start at once.
	Added func(ctx context.Context)
}

// Publish returns the library file. already is true when it was there under this very title.
func (p *Publisher) Publish(ctx context.Context, it Item) (file media.File, already bool, err error) {
	if err := p.Catalog.KeepDoc(ctx, it.Video.DocID); err != nil {
		return media.File{}, false, err
	}
	known, err := p.Catalog.PostOf(ctx, it.Video.DocID)
	if err != nil {
		return media.File{}, false, err
	}
	if known > 0 {
		if old, err := p.Catalog.Get(ctx, known); err == nil && sameTitle(old, it) {
			return old, true, nil
		}
	}
	post, err := p.post(ctx, it, known)
	if err != nil {
		return media.File{}, false, err
	}
	file, err = p.Indexer.Add(ctx, post)
	if err != nil {
		return media.File{}, false, fmt.Errorf("add to the library: %w", err)
	}
	if p.Added != nil {
		p.Added(ctx)
	}
	return file, false, nil
}

// post corrects the post that already holds this document, or makes a new one.
func (p *Publisher) post(ctx context.Context, it Item, known int) (media.File, error) {
	var caption string
	var signer Signer
	if it.Home {
		caption = naming.HomeCaption(it.Title)
	} else {
		caption = naming.RefCaption(it.Title, it.Year, it.Ref, naming.Parse(it.Video.FileName, it.Video.Caption).Label)
		signer = p.Signer()
	}
	if known > 0 {
		file, err := p.retitle(ctx, signer, it, known, caption)
		if err == nil || !errors.Is(err, intake.ErrGone) {
			return file, err
		}
	}
	if signer != nil {
		return signer.Submit(ctx, it.Video.DocID, caption, func(ctx context.Context) (int, error) {
			return p.Channel.PostPrivate(ctx, it.BotID, it.MessageID, intake.RawCaption(caption))
		})
	}
	id, err := p.Channel.PostPrivate(ctx, it.BotID, it.MessageID, caption)
	if err != nil {
		return media.File{}, err
	}
	return p.read(ctx, id)
}

func (p *Publisher) retitle(ctx context.Context, signer Signer, it Item, id int, caption string) (media.File, error) {
	if signer != nil {
		return signer.Retitle(ctx, id, caption)
	}
	file, err := p.read(ctx, id)
	if err != nil {
		return media.File{}, err
	}
	file.Caption = caption
	return file, p.Channel.EditCaption(ctx, it.BotID, id, caption)
}

func (p *Publisher) read(ctx context.Context, id int) (media.File, error) {
	msgs, err := p.Channel.Messages(ctx, []int{id})
	if err != nil {
		return media.File{}, err
	}
	if len(msgs) == 0 || msgs[0].File == nil {
		return media.File{}, fmt.Errorf("%w: message %d", intake.ErrGone, id)
	}
	return *msgs[0].File, nil
}

func sameTitle(f media.File, it Item) bool {
	if it.Home {
		return strings.HasPrefix(f.RelPath, "Home/") && naming.HomeTitle(f.Caption) == strings.TrimSpace(it.Title)
	}
	p := naming.Parse(f.FileName, f.Caption)
	return p.TMDBID == it.Ref.TMDB && p.Episode == it.Ref.Series && p.Season == it.Ref.Season && p.Number == it.Ref.Episode
}
