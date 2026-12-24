package sign

import (
	"crypto/ed25519"
	"encoding/base64"
	"strconv"
	"strings"
)

// IndexPrefix starts the signed line in the caption of a channel index.
const IndexPrefix = "jftg-index:1"

// SignIndex returns the machine line of an index: the channel it lists and the hash of its bytes,
// so that it cannot be edited or posted as the index of another channel.
func (k *Key) SignIndex(channelID int64, hash string) string {
	c := indexText(channelID, hash, k.Public())
	return c + ";s=" + base64.RawURLEncoding.EncodeToString(ed25519.Sign(k.priv, []byte(c)))
}

// VerifyIndexCaption reports that the caption holds a line, signed by the key it carries, for this
// channel and these bytes. It does not say who owns that key.
func VerifyIndexCaption(caption string, channelID int64, hash string) bool {
	for _, line := range strings.Split(caption, "\n") {
		text, sig, ok := strings.Cut(strings.TrimSpace(line), ";s=")
		if !ok || !strings.HasPrefix(text, IndexPrefix+";") {
			continue
		}
		_, encoded, ok := strings.Cut(text, ";pk=")
		if !ok {
			return false
		}
		pub, err := base64.RawURLEncoding.DecodeString(encoded)
		if err != nil || len(pub) != ed25519.PublicKeySize || text != indexText(channelID, hash, pub) {
			return false
		}
		raw, err := base64.RawURLEncoding.DecodeString(sig)
		return err == nil && ed25519.Verify(pub, []byte(text), raw)
	}
	return false
}

func indexText(channelID int64, hash string, pub ed25519.PublicKey) string {
	return IndexPrefix + ";c=" + strconv.FormatInt(channelID, 10) + ";h=" + hash +
		";pk=" + base64.RawURLEncoding.EncodeToString(pub)
}
