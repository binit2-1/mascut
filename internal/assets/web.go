package assets

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"path/filepath"
	"syscall"
	"time"

	"github.com/wrenlyte/mascut/internal/plan"
)

// WebLicense marks a picture from the open web: nobody checked who owns it.
const WebLicense = "unknown license, found on the web (unverified)"

// webProvider searches the whole web for pictures with the Brave Search API.
// A person chooses from the results; automatic drafts do not use it.
var webProvider = &Provider{Name: "web", EnvKey: "BRAVE_API_KEY",
	Terms:  "https://api-dashboard.search.brave.com/documentation (paid per search; pictures belong to their owners, check before publishing)",
	search: webSearch, get: webGet, baseURL: "https://api.search.brave.com"}

func webSearch(c *client, q, kind string, n int) ([]Result, error) {
	if kind != "" && kind != "image" {
		return nil, errors.New("web: only pictures can be searched for on the whole web")
	}
	var r struct {
		Results []struct {
			Title, URL, Source string
			Thumbnail          struct{ Src string }
			Properties         struct{ URL string }
		}
	}
	err := c.getJSON("/res/v1/images/search", url.Values{"q": {q}, "count": {fmt.Sprint(n)}, "safesearch": {"strict"}, "country": {"ALL"}},
		map[string]string{"X-Subscription-Token": c.key}, &r)
	var out []Result
	for _, p := range r.Results {
		if p.Properties.URL == "" {
			continue
		}
		sum := sha256.Sum256([]byte(p.Properties.URL))
		out = append(out, Result{Provider: "web", ID: fmt.Sprintf("%x", sum[:8]), Title: p.Title, Kind: "image", DownloadURL: p.Properties.URL,
			PreviewURL: p.Thumbnail.Src, PageURL: p.URL, Author: p.Source, License: WebLicense})
	}
	return out, err
}

func webGet(*client, string) (Result, error) {
	return Result{}, errors.New("web: results cannot be fetched by id. Add the picture by its address instead: mascut assets add <url>")
}

const maxWebPicture = 40 << 20

// The picture's address comes from a stranger's page, so it must not lead to
// this computer or its network.
var webClient = &http.Client{Timeout: time.Minute, Transport: &http.Transport{
	TLSHandshakeTimeout: 15 * time.Second,
	DialContext: (&net.Dialer{Timeout: 15 * time.Second, Control: func(_, address string, _ syscall.RawConn) error {
		if at, err := netip.ParseAddrPort(address); err != nil || !public(at.Addr().Unmap()) {
			return errors.New("the address is not on the public internet")
		}
		return nil
	}}).DialContext,
}}

var shared = netip.MustParsePrefix("100.64.0.0/10") // inside a provider's own network

func public(a netip.Addr) bool {
	return a.IsGlobalUnicast() && !a.IsPrivate() && !shared.Contains(a)
}

var pictureTypes = map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp", "image/gif": ".gif"}

func (l *Library) addWeb(r Result, id string, o AddOptions) (Entry, error) {
	data, ext, err := webPicture(webClient, r.DownloadURL)
	if err != nil {
		return Entry{}, err
	}
	rel := filepath.Join("files", id+ext)
	if err := writeFile(filepath.Join(l.Dir, rel), data); err != nil {
		return Entry{}, err
	}
	e := Entry{ID: id, Title: r.Title, Tags: o.Tags, Asset: plan.Asset{File: rel, Kind: kindFromExt(ext), Source: r.Provider,
		SourceURL: r.PageURL, License: WebLicense, Author: r.Author, Fetched: today()}}
	return e, l.Put(e)
}

func webPicture(c *http.Client, address string) ([]byte, string, error) {
	u, err := url.Parse(address)
	if err != nil || u.Host == "" || u.Scheme != "https" && u.Scheme != "http" {
		return nil, "", errors.New("this result has no usable address. Choose another picture")
	}
	req, err := http.NewRequest("GET", address, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("%s could not be reached. Choose another picture (%w)", u.Host, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, "", fmt.Errorf("%s does not let programs download this picture (HTTP %d). Choose another one", u.Host, resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxWebPicture+1))
	if err != nil {
		return nil, "", err
	}
	if len(data) > maxWebPicture {
		return nil, "", errors.New("this picture is over 40 MB. Choose another one")
	}
	ext := pictureTypes[http.DetectContentType(bytes.TrimSpace(data[:min(512, len(data))]))]
	if ext == "" {
		return nil, "", fmt.Errorf("%s sent something that is not a picture. Choose another one", u.Host)
	}
	return data, ext, nil
}
