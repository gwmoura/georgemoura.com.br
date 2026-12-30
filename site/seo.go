package main

import (
	"encoding/xml"
	"net/http"
	"strings"
	"time"
)

const (
	siteName     = "George Moura"
	defaultImage = "https://www.gravatar.com/avatar/563562a5c924aac52c903ddf4fd80fa8?s=512"
)

// Page - dados comuns a toda página, usados nas meta tags do layout
type Page struct {
	Title       string
	Description string
	Keywords    string
	Link        string
}

var (
	homePage = Page{
		Title:       "Desenvolvedor de software",
		Description: "Site de George Moura, desenvolvedor de software em Salvador. Posts sobre Docker, MySQL, NGINX, Vim e Ruby, ferramentas online e o podcast Deploy de Segunda.",
		Keywords:    "george moura,desenvolvedor de software,blog de programação",
		Link:        "/",
	}
	blogPage = Page{
		Title:       "Blog",
		Description: "Tutoriais e artigos de George Moura sobre desenvolvimento de software: Docker, MySQL, NGINX, Vim, Ruby, automação e arquitetura.",
		Keywords:    "blog,programação,docker,mysql,nginx,ruby",
		Link:        "/blog",
	}
	contatosPage = Page{
		Title:       "Contatos",
		Description: "Fale com George Moura, desenvolvedor de software em Salvador, por telefone ou e-mail.",
		Keywords:    "contato,george moura",
		Link:        "/contatos",
	}
	euliPage = Page{
		Title:       "Eu Li",
		Description: "Resenhas dos livros que George Moura leu, com um resumo das ideias principais e para quem cada leitura é indicada.",
		Keywords:    "livros,resenhas,resumo de livros",
		Link:        "/euli",
	}
	natalPage = Page{
		Title:       "Página para o natal da família",
		Description: "Página para o natal da família",
		Keywords:    "natal, família",
		Link:        "/natal",
	}
	// Currículos por idioma. O Link é a URL canônica de cada um.
	cvPages = map[string]Page{
		"br": {
			Title:       "Currículo",
			Description: "Currículo de George Moura, desenvolvedor de software: experiência profissional, habilidades e projetos open source.",
			Keywords:    "currículo,desenvolvedor de software,go,ruby,php,python",
			Link:        "/curriculo",
		},
		"en": {
			Title:       "Resume",
			Description: "Resume of George Moura, software developer based in Salvador, Brazil: professional experience, skills and open source projects.",
			Keywords:    "resume,software developer,go,ruby,php,python",
			Link:        "/curriculo/en",
		},
	}
)

// CVPage - página do currículo em um dos idiomas
type CVPage struct {
	Page
	Locale   string
	YearsOld int
}

// Alternate - versão da página em outro idioma (hreflang)
type Alternate struct {
	Lang string
	URL  string
}

// SEO - meta tags e dados estruturados de uma página, montados no layout
type SEO struct {
	Title       string
	Description string
	Keywords    string
	Canonical   string
	Lang        string
	Type        string
	Image       string
	PublishedAt string
	Alternates  []Alternate
	JSONLD      interface{}
}

type ld map[string]interface{}

func absURL(path string) string {
	return "https://" + domain + path
}

// seo monta as meta tags a partir dos dados enviados ao template. É a função
// "seo" dos templates.
func seo(data interface{}) SEO {
	s := SEO{Lang: "pt-BR", Type: "website", Image: defaultImage}
	var graph []ld

	switch p := data.(type) {
	case PostPage:
		graph = s.article(p.Post, "Blog", blogPage.Link)
	case Post:
		graph = s.article(p, euliPage.Title, euliPage.Link)
	case Tool:
		graph = s.tool(p)
	case IPPage:
		graph = s.tool(p.Tool)
	case PodcastPage:
		s.fill(Page{p.Title, p.Description, p.Keywords, p.Link})
		s.Title = p.Title // o nome do podcast já traz "George Moura"
		s.Image = p.CoverURL
		graph = []ld{podcastLD(p)}
	case CVPage:
		s.fill(p.Page)
		if p.Locale == "en" {
			s.Lang = "en"
		}
		s.Type = "profile"
		s.Alternates = []Alternate{
			{"pt-BR", absURL(cvPages["br"].Link)},
			{"en", absURL(cvPages["en"].Link)},
		}
		graph = []ld{{"@type": "ProfilePage", "url": s.Canonical, "inLanguage": s.Lang, "mainEntity": authorRef()}}
	case ListPage:
		s.fill(p.Page)
		if p.Link == homePage.Link {
			s.Title = siteName + " | " + p.Title
			graph = []ld{{
				"@type":       "WebSite",
				"@id":         absURL("/#website"),
				"url":         absURL("/"),
				"name":        siteName,
				"description": p.Description,
				"inLanguage":  "pt-BR",
				"publisher":   authorRef(),
			}}
		}
	case ToolsPage:
		s.fill(p.Page)
	case Page:
		s.fill(p)
	}

	s.JSONLD = ld{"@context": "https://schema.org", "@graph": append(graph, personLD())}
	return s
}

func (s *SEO) fill(p Page) {
	s.Title = p.Title + " | " + siteName
	s.Description = p.Description
	s.Keywords = p.Keywords
	s.Canonical = absURL(p.Link)
}

func (s *SEO) article(p Post, section string, sectionLink string) []ld {
	s.fill(Page{p.Title, p.Description, p.Keywords, p.Link})
	s.Type = "article"
	s.PublishedAt = p.CreatedAt.Format(time.RFC3339)
	posting := ld{
		"@type":            "BlogPosting",
		"headline":         p.Title,
		"description":      p.Description,
		"url":              s.Canonical,
		"mainEntityOfPage": s.Canonical,
		"datePublished":    s.PublishedAt,
		"inLanguage":       "pt-BR",
		"publisher":        authorRef(),
	}
	if !p.GeneratedByAI {
		posting["author"] = authorRef()
	}
	return []ld{
		posting,
		breadcrumbLD(section, sectionLink, p.Title, p.Link),
	}
}

func (s *SEO) tool(t Tool) []ld {
	s.fill(Page{t.Title, t.Description, t.Keywords, t.Link})
	return []ld{
		{
			"@type":               "WebApplication",
			"name":                t.Title,
			"description":         t.Description,
			"url":                 s.Canonical,
			"applicationCategory": "UtilitiesApplication",
			"operatingSystem":     "Any",
			"inLanguage":          "pt-BR",
			"offers":              ld{"@type": "Offer", "price": "0", "priceCurrency": "BRL"},
			"author":              authorRef(),
		},
		breadcrumbLD(ferramentasPage.Title, ferramentasPage.Link, t.Title, t.Link),
	}
}

func authorRef() ld {
	return ld{"@type": "Person", "@id": absURL("/#george"), "name": authorName, "url": absURL("/")}
}

func personLD() ld {
	p := authorRef()
	p["jobTitle"] = "Desenvolvedor de software"
	p["image"] = defaultImage
	p["sameAs"] = []string{
		"https://github.com/gwmoura",
		"https://twitter.com/georgemoura",
		"https://www.facebook.com/gwmoura",
	}
	return p
}

func breadcrumbLD(section string, sectionLink string, title string, link string) ld {
	return ld{
		"@type": "BreadcrumbList",
		"itemListElement": []ld{
			{"@type": "ListItem", "position": 1, "name": section, "item": absURL(sectionLink)},
			{"@type": "ListItem", "position": 2, "name": title, "item": absURL(link)},
		},
	}
}

func podcastLD(p PodcastPage) ld {
	episodes := []ld{}
	for _, e := range p.Episodes {
		episode := ld{"@type": "PodcastEpisode", "name": e.Title, "description": e.Description}
		if e.ISODate != "" {
			episode["datePublished"] = e.ISODate
		}
		if e.AudioURL != "" {
			episode["associatedMedia"] = ld{"@type": "MediaObject", "contentUrl": e.AudioURL}
		}
		episodes = append(episodes, episode)
	}
	return ld{
		"@type":       "PodcastSeries",
		"name":        p.PodcastTitle,
		"description": p.Description,
		"url":         absURL(p.Link),
		"image":       p.CoverURL,
		"webFeed":     p.FeedURL,
		"inLanguage":  "pt-BR",
		"author":      authorRef(),
		"hasPart":     episodes,
	}
}

type sitemapURL struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod,omitempty"`
}

type sitemapURLSet struct {
	XMLName xml.Name     `xml:"urlset"`
	Xmlns   string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

// sitemap lista as páginas indexáveis. Posts, livros e ferramentas novos
// entram sozinhos.
func sitemap(res http.ResponseWriter) {
	set := sitemapURLSet{Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	for _, link := range []string{
		homePage.Link, blogPage.Link, ferramentasPage.Link, "/podcast", euliPage.Link,
		contatosPage.Link, cvPages["br"].Link, cvPages["en"].Link,
	} {
		set.URLs = append(set.URLs, sitemapURL{Loc: absURL(link)})
	}
	for _, tool := range tools {
		set.URLs = append(set.URLs, sitemapURL{Loc: absURL(tool.Link)})
	}
	for _, list := range [][]Post{posts, books} {
		for _, post := range list {
			set.URLs = append(set.URLs, sitemapURL{absURL(post.Link), post.CreatedAt.Format("2006-01-02")})
		}
	}

	data, err := xml.MarshalIndent(set, "", "  ")
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}
	res.Header().Set("Content-Type", "application/xml; charset=utf-8")
	_, _ = res.Write(append([]byte(xml.Header), data...))
}

// redirectWWW evita conteúdo duplicado: www.dominio responde 301 para o
// domínio principal.
func redirectWWW(res http.ResponseWriter, req *http.Request) {
	if strings.EqualFold(req.Host, "www."+domain) {
		http.Redirect(res, req, "https://"+domain+req.URL.RequestURI(), http.StatusMovedPermanently)
	}
}
