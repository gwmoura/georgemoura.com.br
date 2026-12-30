package main

import (
	"net/http"
	"strings"
	"testing"
)

const samplePodcastRSS = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd"
     xmlns:atom="http://www.w3.org/2005/Atom"
     xmlns:content="http://purl.org/rss/1.0/modules/content/">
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
    <content:encoded><![CDATA[<ul><li>00:24 A tese</li></ul>]]></content:encoded>
    <enclosure url="https://example.com/ep2.mp3" length="2000" type="audio/mpeg"/>
    <guid isPermaLink="false">ep-2</guid>
    <pubDate>Fri, 25 Dec 2026 22:17:48 +0000</pubDate>
    <itunes:duration>1064</itunes:duration>
  </item>
</channel>
</rss>`

func TestParsePodcastRSS(t *testing.T) {
	feedURL := "https://georgemoura.com.br/podcast/feed.xml"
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
	if page.Episodes[0].Notes != `<ul><li><a href="https://example.com/ep2.mp3#t=24" data-seek="24" aria-label="Ouvir a partir de 00:24">00:24</a> A tese</li></ul>` {
		t.Fatalf("unexpected notes: %q", page.Episodes[0].Notes)
	}
	// sem content:encoded, a página usa a descrição
	if page.Episodes[1].Notes != "" || page.Episodes[1].Description != "Primeiro episódio." {
		t.Fatalf("unexpected notes/description: %q / %q", page.Episodes[1].Notes, page.Episodes[1].Description)
	}
	if len(page.Apps) == 0 {
		t.Fatal("expected subscribe apps to be populated")
	}
}

func TestLinkPodcastTimestamps(t *testing.T) {
	got := linkPodcastTimestamps("<li>1:02:03 Fim às 10:30</li>", "https://example.com/a.mp3")
	want := `<li><a href="https://example.com/a.mp3#t=3723" data-seek="3723" aria-label="Ouvir a partir de 1:02:03">1:02:03</a> Fim às 10:30</li>`
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got := linkPodcastTimestamps("<li>00:24 A tese</li>", ""); got != "<li>00:24 A tese</li>" {
		t.Fatalf("sem áudio não deveria criar link: %q", got)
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
		{"18:04", "18:04"},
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

func TestPodcastRouteAndFeed(t *testing.T) {
	for _, path := range []string{"/podcast", "/podcast/"} {
		response := DoRequest("GET", path)
		if response.Code != http.StatusOK {
			t.Fatalf("GET %s expected 200, got %d: %s", path, response.Code, response.Body.String())
		}
		body := response.Body.String()
		if strings.Contains(body, "ZgotmplZ") {
			t.Fatalf("GET %s rendered HTML contains ZgotmplZ", path)
		}
		for _, expected := range []string{
			"Deploy de Segunda com George Moura",
			"2026-W52",
			"https://storage.googleapis.com/george-moura-site.appspot.com/podcast/capa.jpg",
			"https://storage.googleapis.com/george-moura-site.appspot.com/podcast/episodios/2026-w52.mp3",
			"18:04",
			`data-seek="24" aria-label="Ouvir a partir de 00:24">00:24</a> A tese da semana`,
			`src="/js/site.js?v=` + assetVersion + `"`,
			"Apple Podcasts",
			"Pocket Casts",
			"Overcast",
			"Castro",
			"AntennaPod",
			"podcast://georgemoura.com.br/podcast/feed.xml",
			"pktc://subscribe/georgemoura.com.br/podcast/feed.xml",
			"overcast://x-callback-url/add?url=https%3A%2F%2Fgeorgemoura.com.br%2Fpodcast%2Ffeed.xml",
			"castro://subscribe/georgemoura.com.br/podcast/feed.xml",
			"https://antennapod.org/deeplink/subscribe/?url=https%3A%2F%2Fgeorgemoura.com.br%2Fpodcast%2Ffeed.xml",
		} {
			if !strings.Contains(body, expected) {
				t.Fatalf("GET %s expected response body to contain %q", path, expected)
			}
		}
	}

	feedResp := DoRequest("GET", "/podcast/feed.xml")
	if feedResp.Code != http.StatusOK {
		t.Fatalf("GET /podcast/feed.xml expected 200, got %d", feedResp.Code)
	}
	if ct := feedResp.Header().Get("Content-Type"); !strings.Contains(ct, "application/rss+xml") {
		t.Fatalf("expected RSS content-type, got %q", ct)
	}
	if !strings.Contains(feedResp.Body.String(), "deploy-de-segunda-2026-w52") {
		t.Fatal("expected feed.xml to contain episode guid")
	}
}
