package gui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wrenlyte/mascut/internal/assets"
	"github.com/wrenlyte/mascut/internal/envfile"
	"github.com/wrenlyte/mascut/internal/voice"
)

// Connection is an outside service the user can give Mascut a key for. The
// key itself never goes to the page, only whether there is one.
type Connection struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Gives string `json:"gives"`
	Cost  string `json:"cost"`
	Page  string `json:"page"` // where to get a key
	Set   bool   `json:"set"`
	env   string
}

var connections = []Connection{
	{ID: "elevenlabs", Name: "ElevenLabs", Gives: "Voices", Cost: "Paid, about $0.05 for 30 seconds", Page: "https://elevenlabs.io/app/settings/api-keys", env: "ELEVENLABS_API_KEY"},
	{ID: "sarvam", Name: "Sarvam", Gives: "Indian voices in English and Hindi, and your own cloned voice", Cost: "Paid, about ₹2 for 30 seconds", Page: "https://dashboard.sarvam.ai", env: "SARVAM_API_KEY"},
	{ID: "giphy", Name: "Giphy", Gives: "GIFs and stickers", Cost: "Free, 100 searches an hour", Page: "https://developers.giphy.com/dashboard/", env: "GIPHY_API_KEY"},
	{ID: "unsplash", Name: "Unsplash", Gives: "Photos", Cost: "Free", Page: "https://unsplash.com/oauth/applications", env: "UNSPLASH_ACCESS_KEY"},
	{ID: "pexels", Name: "Pexels", Gives: "Photos and videos", Cost: "Free", Page: "https://www.pexels.com/api/", env: "PEXELS_API_KEY"},
	{ID: "pixabay", Name: "Pixabay", Gives: "Photos and videos", Cost: "Free", Page: "https://pixabay.com/api/docs/", env: "PIXABAY_API_KEY"},
	{ID: "web", Name: "Brave Search", Gives: "Pictures from the whole internet", Cost: "$5 for 1,000 searches, the first $5 each month are free. Needs a card.", Page: "https://api-dashboard.search.brave.com/app/keys", env: "BRAVE_API_KEY"},
}

// Connections lists the services and whether each has a key.
func (s *Service) Connections() []Connection {
	out := slices.Clone(connections)
	for i := range out {
		out[i].Set = os.Getenv(out[i].env) != ""
	}
	return out
}

func connection(id string) (Connection, error) {
	i := slices.IndexFunc(connections, func(c Connection) bool { return c.ID == id })
	if i < 0 {
		return Connection{}, fmt.Errorf("unknown service %q", id)
	}
	return connections[i], nil
}

// SaveKey keeps a key in the user's own settings folder, readable only by
// them. An empty key removes it.
func (s *Service) SaveKey(id, key string) ([]Connection, error) {
	c, err := connection(id)
	if err != nil {
		return nil, err
	}
	// Beside gui.json: the same file envfile.LoadDefaults reads at the start.
	if err := envfile.Set(filepath.Join(filepath.Dir(s.SettingsPath), ".env"), c.env, key); err != nil {
		return nil, err
	}
	return s.Connections(), nil
}

// CheckKey tries a key with one small request and says how it went.
func (s *Service) CheckKey(ctx context.Context, id string) (string, error) {
	c, err := connection(id)
	if err != nil {
		return "", err
	}
	if os.Getenv(c.env) == "" {
		return "", errors.New("there is no key yet")
	}
	switch id {
	case "elevenlabs":
		vs, err := voice.List(ctx, id, "en")
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Works. %d voices in your account.", len(vs)), nil
	case "sarvam":
		own, err := voice.SarvamOwn(ctx)
		if err != nil {
			return "", err
		}
		switch len(own) {
		case 0:
			return "Works. There are no voices of your own in this Sarvam workspace yet.", nil
		case 1:
			return fmt.Sprintf("Works. Your voice %q is in the list of voices.", own[0].Name), nil
		}
		return fmt.Sprintf("Works. %d voices of your own are in the list of voices.", len(own)), nil
	}
	p, err := assets.ProviderByName(id)
	if err != nil {
		return "", err
	}
	if _, err := p.Search("cat", "", 3); err != nil {
		if strings.Contains(err.Error(), "HTTP 401") || strings.Contains(err.Error(), "HTTP 403") || id == "pixabay" && strings.Contains(err.Error(), "HTTP 400") {
			return "", fmt.Errorf("%s did not accept this key", c.Name)
		}
		return "", err
	}
	return "Works.", nil
}

// KeyPage is where a service hands out keys.
func (s *Service) KeyPage(id string) string {
	c, _ := connection(id)
	return c.Page
}
