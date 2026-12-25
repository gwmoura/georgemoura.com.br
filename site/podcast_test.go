package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const samplePodcastRSS = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd"
     xmlns:atom="http://www.w3.org/2005/Atom">
<channel>
  <title>Deploy de Segunda com George Moura</title>
  <description>Se atualize tomando um cafezinho.</description>
  <itunes:image href="https://example.com/cover.png"/>
  <item>
    <title>Episódio 1</title>
    <description>Primeiro episódio.</description>
    <enclosure url="https://example.com/ep1.mp3" length="1000" type="audio/mpeg"/>
    <guid isPermaLink="false">ep-1</guid>
    <pubDate>Fri, 18 Dec 2026 22:00:00 +0000</pubDate>
    <itunes:duration>615</itunes:duration>
  </item>
  <item>
    <title>Episódio 2</title>
    <description>Segundo episódio.</description>
    <enclosure url="https://example.com/ep2.mp3" length="2000" type="audio/mpeg"/>
    <guid isPermaLink="false">ep-2</guid>
    <pubDate>Fri, 25 Dec 2026 22:17:48 +0000</pubDate>
    <itunes:duration>1064</itunes:duration>
  </item>
</channel>
</rss>`

func TestParsePodcastRSS(t *testing.T) {
	feedURL := "https://example.com/feed.xml"
	page, err := parsePodcastRSS([]byte(samplePodcastRSS), feedURL)
	if err != nil {
		t.Fatalf("unexpected error parsing RSS: %v", err)
	}
	if page.PodcastTitle != "Deploy de Segunda com George Moura" {
		t.Fatalf("unexpected title: %q", page.PodcastTitle)
	}
	if page.CoverURL != "https://example.com/cover.png" {
		t.Fatalf("unexpected cover URL: %q", page.CoverURL)
	}
	if len(page.Episodes) != 2 {
		t.Fatalf("expected 2 episodes, got %d", len(page.Episodes))
	}
	// mais recente primeiro
	if page.Episodes[0].Title != "Episódio 2" {
		t.Fatalf("expected newest episode first, got %q", page.Episodes[0].Title)
	}
	if page.Episodes[0].DateLabel != "25/12/2026" {
		t.Fatalf("unexpected date label: %q", page.Episodes[0].DateLabel)
	}
	if page.Episodes[0].Duration != "17:44" {
		t.Fatalf("unexpected duration: %q", page.Episodes[0].Duration)
	}
	if page.Episodes[0].AudioURL != "https://example.com/ep2.mp3" {
		t.Fatalf("unexpected audio URL: %q", page.Episodes[0].AudioURL)
	}
	if len(page.Apps) == 0 {
		t.Fatal("expected subscribe apps to be populated")
	}
}

func TestFormatPodcastDuration(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"1064", "17:44"},
		{"615", "10:15"},
		{"3661", "1:01:01"},
		{"12:34", "12:34"},
		{"", ""},
		{"invalid", ""},
		{"0", ""},
	}
	for _, c := range cases {
		if got := formatPodcastDuration(c.in); got != c.want {
			t.Fatalf("formatPodcastDuration(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestPodcastRoute(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = w.Write([]byte(samplePodcastRSS))
	}))
	defer srv.Close()

	origURL := podcastFeedURL
	podcastFeedURL = srv.URL
	podcastCacheMu.Lock()
	podcastCachedPage = nil
	podcastCacheMu.Unlock()
	defer func() {
		podcastFeedURL = origURL
		podcastCacheMu.Lock()
		podcastCachedPage = nil
		podcastCacheMu.Unlock()
	}()

	response := DoRequest("GET", "/podcast")
	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", response.Code, response.Body.String())
	}
	body := response.Body.String()
	if strings.Contains(body, "ZgotmplZ") {
		t.Fatal("rendered HTML contains ZgotmplZ (escaped deep link URL)")
	}
	for _, expected := range []string{
		"Deploy de Segunda com George Moura",
		"Episódio 2",
		"https://example.com/ep2.mp3",
		"17:44",
		"Apple Podcasts",
		"Pocket Casts",
		"Overcast",
		"Castro",
		"AntennaPod",
		"podcast://",
		"pktc://subscribe/",
		"overcast://x-callback-url/add?url=",
		"castro://subscribe/",
		"https://antennapod.org/deeplink/subscribe/?url=",
		srv.URL,
	} {
		if !strings.Contains(body, expected) {
			t.Fatalf("expected response body to contain %q", expected)
		}
	}
}
