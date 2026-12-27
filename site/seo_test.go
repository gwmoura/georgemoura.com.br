package main

import (
	"encoding/json"
	"encoding/xml"
	"html"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

var titleTag = regexp.MustCompile(`<title>(.*?)</title>`)
var descriptionTag = regexp.MustCompile(`<meta name="description" content="(.*?)">`)
var canonicalTag = regexp.MustCompile(`<link rel="canonical" href="(.*?)">`)
var jsonLDTag = regexp.MustCompile(`(?s)<script type="application/ld\+json">(.*?)</script>`)

// Toda página do sitemap precisa abrir, ser a própria canônica e ter título,
// descrição, um único h1 e dados estruturados válidos.
func TestSitemapPages(t *testing.T) {
	response := DoRequest("GET", "/sitemap.xml")
	var set sitemapURLSet
	if err := xml.Unmarshal(response.Body.Bytes(), &set); err != nil {
		t.Fatal(err)
	}
	if expected := 8 + len(tools) + len(posts) + len(books); len(set.URLs) != expected {
		t.Fatalf("Sitemap expected %d URLs but receive %d", expected, len(set.URLs))
	}

	titles := map[string]string{}
	descriptions := map[string]string{}
	find := func(re *regexp.Regexp, body string) string {
		if m := re.FindStringSubmatch(body); m != nil {
			return html.UnescapeString(m[1])
		}
		return ""
	}
	for _, u := range set.URLs {
		response := DoRequest("GET", strings.TrimPrefix(u.Loc, "https://"+domain))
		body := response.Body.String()
		if response.Code != http.StatusOK {
			t.Errorf("%s: status %d", u.Loc, response.Code)
			continue
		}
		if canonical := find(canonicalTag, body); canonical != u.Loc {
			t.Errorf("%s: canonical %q", u.Loc, canonical)
		}
		title, description := find(titleTag, body), find(descriptionTag, body)
		if title == "" || titles[title] != "" {
			t.Errorf("%s: title %q vazio ou repetido em %q", u.Loc, title, titles[title])
		}
		if description == "" || descriptions[description] != "" {
			t.Errorf("%s: description %q vazia ou repetida em %q", u.Loc, description, descriptions[description])
		}
		titles[title], descriptions[description] = u.Loc, u.Loc
		if n := strings.Count(body, "<h1"); n != 1 {
			t.Errorf("%s: %d h1", u.Loc, n)
		}
		var data map[string]interface{}
		m := jsonLDTag.FindStringSubmatch(body)
		if m == nil {
			t.Errorf("%s: sem JSON-LD", u.Loc)
		} else if err := json.Unmarshal([]byte(m[1]), &data); err != nil {
			t.Errorf("%s: JSON-LD inválido: %v", u.Loc, err)
		}
	}
}

func TestCVLocales(t *testing.T) {
	for path, code := range map[string]int{
		"/curriculo/pt-br": http.StatusOK,
		"/cv/en":           http.StatusOK,
		"/curriculo/xx":    http.StatusNotFound,
		"/home":            http.StatusNotFound,
	} {
		if response := DoRequest("GET", path); response.Code != code {
			t.Errorf("%s: expected %d but receive %d", path, code, response.Code)
		}
	}
}

func TestRedirectWWW(t *testing.T) {
	setUp()
	setRoutes()
	req := httptest.NewRequest("GET", "http://www."+domain+"/blog?a=1", nil)
	response := httptest.NewRecorder()
	MyInstance.ServeHTTP(response, req)
	if response.Code != http.StatusMovedPermanently || response.Header().Get("Location") != absURL("/blog?a=1") {
		t.Fatalf("Redirect inesperado: %d %q", response.Code, response.Header().Get("Location"))
	}
}
