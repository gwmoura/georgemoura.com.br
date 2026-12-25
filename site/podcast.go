package main

import (
	"encoding/xml"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/martini-contrib/render"
)

const (
	defaultPodcastFeedPath = "data/podcast/feed.xml"
	defaultPodcastFeedURL  = "https://georgemoura.com.br/podcast/feed.xml"
	podcastCoverFallback   = "https://storage.googleapis.com/george-moura-site.appspot.com/podcast/capa.jpg"
)

var (
	podcastFeedPath = defaultPodcastFeedPath
	podcastFeedURL  = defaultPodcastFeedURL
)

// PodcastApp - link para assinar o podcast em um aplicativo
type PodcastApp struct {
	Name string
	URL  template.URL
}

// PodcastEpisode - episódio exibido na página /podcast
type PodcastEpisode struct {
	Title       string
	Description string
	AudioURL    string
	GUID        string
	PublishedAt time.Time
	DateLabel   string
	ISODate     string
	Duration    string
}

// PodcastPage - dados enviados para o template podcast.tmpl
type PodcastPage struct {
	Title        string
	Description  string
	Keywords     string
	Link         string
	PodcastTitle string
	FeedURL      string
	CoverURL     string
	Apps         []PodcastApp
	Episodes     []PodcastEpisode
	LoadError    bool
}

type podcastRSS struct {
	Channel podcastChannel `xml:"channel"`
}

type podcastChannel struct {
	Title       string `xml:"title"`
	Description string `xml:"description"`
	ItunesImage struct {
		Href string `xml:"href,attr"`
	} `xml:"http://www.itunes.com/dtds/podcast-1.0.dtd image"`
	Image podcastImage  `xml:"image"`
	Items []podcastItem `xml:"item"`
}

type podcastImage struct {
	URL string `xml:"url"`
}

type podcastItem struct {
	Title       string           `xml:"title"`
	Description string           `xml:"description"`
	Enclosure   podcastEnclosure `xml:"enclosure"`
	GUID        string           `xml:"guid"`
	PubDate     string           `xml:"pubDate"`
	Duration    string           `xml:"http://www.itunes.com/dtds/podcast-1.0.dtd duration"`
}

type podcastEnclosure struct {
	URL  string `xml:"url,attr"`
	Type string `xml:"type,attr"`
}

func podcast(r render.Render) {
	page := getPodcastPage()
	r.HTML(200, "podcast", page)
}

func podcastFeed(res http.ResponseWriter) {
	data, err := os.ReadFile(podcastFeedPath)
	if err != nil {
		http.Error(res, "Feed not found", http.StatusNotFound)
		return
	}
	res.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	res.WriteHeader(http.StatusOK)
	_, _ = res.Write(data)
}

func getPodcastPage() PodcastPage {
	data, err := os.ReadFile(podcastFeedPath)
	if err != nil {
		return fallbackPodcastPage(podcastFeedURL)
	}
	page, err := parsePodcastRSS(data, podcastFeedURL)
	if err != nil {
		return fallbackPodcastPage(podcastFeedURL)
	}
	return page
}

func fallbackPodcastPage(feedURL string) PodcastPage {
	title := "Deploy de Segunda com George Moura"
	return PodcastPage{
		Title:        "Podcast — " + title,
		PodcastTitle: title,
		Description:  "Se atualize tomando um cafezinho. Toda segunda de manhã, George Moura e Alice conversam sobre as newsletters técnicas da semana — Ruby, Python, Go, PHP, carreira e engenharia de software.",
		Keywords:     "podcast,deploy de segunda,tecnologia,programacao,ruby,python,go,php,engenharia de software,carreira",
		Link:         "/podcast",
		FeedURL:      feedURL,
		CoverURL:     podcastCoverFallback,
		Apps:         podcastSubscribeApps(feedURL),
		LoadError:    true,
	}
}

func parsePodcastRSS(data []byte, feedURL string) (PodcastPage, error) {
	var rss podcastRSS
	if err := xml.Unmarshal(data, &rss); err != nil {
		return PodcastPage{}, err
	}

	ch := rss.Channel
	title := strings.TrimSpace(ch.Title)
	if title == "" {
		title = "Deploy de Segunda com George Moura"
	}

	description := strings.TrimSpace(ch.Description)
	if description == "" {
		description = "Podcast Deploy de Segunda com George Moura."
	}

	coverURL := strings.TrimSpace(ch.ItunesImage.Href)
	if coverURL == "" {
		coverURL = strings.TrimSpace(ch.Image.URL)
	}
	if coverURL == "" {
		coverURL = podcastCoverFallback
	}

	episodes := make([]PodcastEpisode, 0, len(ch.Items))
	for _, item := range ch.Items {
		pub := parsePodcastDate(item.PubDate)
		dateLabel := ""
		isoDate := ""
		if !pub.IsZero() {
			dateLabel = pub.Format("02/01/2006")
			isoDate = pub.Format("2006-01-02")
		}
		episodes = append(episodes, PodcastEpisode{
			Title:       strings.TrimSpace(item.Title),
			Description: strings.TrimSpace(item.Description),
			AudioURL:    strings.TrimSpace(item.Enclosure.URL),
			GUID:        strings.TrimSpace(item.GUID),
			PublishedAt: pub,
			DateLabel:   dateLabel,
			ISODate:     isoDate,
			Duration:    formatPodcastDuration(item.Duration),
		})
	}

	sort.SliceStable(episodes, func(i, j int) bool {
		return episodes[i].PublishedAt.After(episodes[j].PublishedAt)
	})

	return PodcastPage{
		Title:        "Podcast — " + title,
		PodcastTitle: title,
		Description:  description,
		Keywords:     "podcast,deploy de segunda,tecnologia,programacao,ruby,python,go,php,engenharia de software,carreira",
		Link:         "/podcast",
		FeedURL:      feedURL,
		CoverURL:     coverURL,
		Apps:         podcastSubscribeApps(feedURL),
		Episodes:     episodes,
	}, nil
}

func podcastSubscribeApps(feedURL string) []PodcastApp {
	withoutScheme := strings.TrimPrefix(strings.TrimPrefix(feedURL, "https://"), "http://")
	encoded := url.QueryEscape(feedURL)

	return []PodcastApp{
		{Name: "Apple Podcasts", URL: template.URL("podcast://" + withoutScheme)},
		{Name: "Pocket Casts", URL: template.URL("pktc://subscribe/" + withoutScheme)},
		{Name: "Overcast", URL: template.URL("overcast://x-callback-url/add?url=" + encoded)},
		{Name: "Castro", URL: template.URL("castro://subscribe/" + withoutScheme)},
		{Name: "AntennaPod", URL: template.URL("https://antennapod.org/deeplink/subscribe/?url=" + encoded)},
	}
}

func parsePodcastDate(raw string) time.Time {
	raw = strings.TrimSpace(raw)
	layouts := []string{
		time.RFC1123Z,
		time.RFC1123,
		time.RFC822Z,
		time.RFC822,
		"Mon, 2 Jan 2006 15:04:05 -0700",
		"Mon, 2 Jan 2006 15:04:05 MST",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, raw); err == nil {
			return t
		}
	}
	return time.Time{}
}

func formatPodcastDuration(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if strings.Contains(raw, ":") {
		return raw
	}
	secs, err := strconv.Atoi(raw)
	if err != nil || secs <= 0 {
		return ""
	}
	hours := secs / 3600
	mins := (secs % 3600) / 60
	remSecs := secs % 60
	if hours > 0 {
		return fmt.Sprintf("%d:%02d:%02d", hours, mins, remSecs)
	}
	return fmt.Sprintf("%d:%02d", mins, remSecs)
}
