package main

import (
	"encoding/xml"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/martini-contrib/render"
)

const (
	defaultPodcastFeedURL = "https://muse.ai/podcasts/feed/884649661391627/b89dd0d7-f331-4034-9cea-979b290adc28"
	podcastMuseURL        = "https://muse.ai/s/deploy-de-segunda-assinar-bxi7k8xzxvxb9xlxh/fo63BXmuwlvYbcexX5wHG5kIBF6b9AGtZLDcKa9o0wg"
	podcastCoverFallback  = "https://muse.ai/podcasts/media/884649661391627/b89dd0d7-f331-4034-9cea-979b290adc28/cover.png"
	podcastCacheTTL       = 15 * time.Minute
	podcastFetchTimeout   = 5 * time.Second
)

var (
	podcastFeedURL = defaultPodcastFeedURL

	podcastCacheMu      sync.RWMutex
	podcastCachedPage   *PodcastPage
	podcastCacheExpires time.Time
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
	MuseURL      string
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

func getPodcastPage() PodcastPage {
	podcastCacheMu.RLock()
	if podcastCachedPage != nil && time.Now().Before(podcastCacheExpires) {
		cached := *podcastCachedPage
		podcastCacheMu.RUnlock()
		return cached
	}
	stale := podcastCachedPage
	podcastCacheMu.RUnlock()

	client := &http.Client{Timeout: podcastFetchTimeout}
	resp, err := client.Get(podcastFeedURL)
	if err == nil {
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			body, readErr := io.ReadAll(io.LimitReader(resp.Body, 5<<20))
			if readErr == nil {
				if parsed, parseErr := parsePodcastRSS(body, podcastFeedURL); parseErr == nil {
					podcastCacheMu.Lock()
					podcastCachedPage = &parsed
					podcastCacheExpires = time.Now().Add(podcastCacheTTL)
					podcastCacheMu.Unlock()
					return parsed
				}
			}
		}
	}

	if stale != nil {
		return *stale
	}

	return fallbackPodcastPage(podcastFeedURL)
}

func fallbackPodcastPage(feedURL string) PodcastPage {
	title := "Deploy de Segunda com George Moura"
	return PodcastPage{
		Title:        "Podcast — " + title,
		PodcastTitle: title,
		Description:  "Se atualize tomando um cafezinho. Toda semana, George Moura e Alice conversam sobre as principais novidades de Ruby, Python, Go, PHP, carreira e engenharia de software.",
		Keywords:     "podcast,deploy de segunda,tecnologia,programacao,ruby,python,go,php,engenharia de software,carreira",
		Link:         "/podcast",
		FeedURL:      feedURL,
		MuseURL:      podcastMuseURL,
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
		MuseURL:      podcastMuseURL,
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
