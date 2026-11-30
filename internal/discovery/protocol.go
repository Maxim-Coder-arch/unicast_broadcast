package discovery

import "strings"

const (
	DiscoverMessage = "DISCOVER"
	OfferPrefix     = "OFFER|"
	DefaultPort     = 5001
)

func Offer(name string) []byte {
	return []byte(OfferPrefix + name)
}

func IsDiscover(payload []byte) bool {
	return string(payload) == DiscoverMessage
}

func ParseOffer(payload []byte) (string, bool) {
	text := string(payload)
	if !strings.HasPrefix(text, OfferPrefix) {
		return "", false
	}
	name := strings.TrimPrefix(text, OfferPrefix)
	if name == "" {
		return "", false
	}
	return name, true
}
