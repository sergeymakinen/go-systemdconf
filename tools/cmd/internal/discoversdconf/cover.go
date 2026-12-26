package main

import (
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/sergeymakinen/go-systemdconf/v4/tools/cmd/internal/common"
	"gopkg.in/yaml.v3"
)

var (
	configGroups = []string{
		"Unit directives",
		"Network directives",
		"systemd.nspawn(5) directives",
		"Program configuration options",
		"Miscellaneous options and directives",
	}
	ignoredPages = []string{
		manURL + "systemd.net-naming-scheme.html",
	}
)

func cover(cfgpath string) int {
	b, err := os.ReadFile(cfgpath)
	if err != nil {
		log.Fatalf("failed to read %q: %v", cfgpath, err)
	}

	var cfg yaml.Node
	if err := yaml.Unmarshal(b, &cfg); err != nil {
		log.Fatalf("failed to parse config: %v", err)
	}

	pages := map[string][]string{} // map[url][]anchor
	collectAnchors(&cfg, pages)
	if len(pages) == 0 {
		log.Fatalf("no URLs in %q", cfgpath)
	}

	groups := directiveGroups()
	for _, title := range configGroups {
		i := slices.IndexFunc(groups, func(group directiveGroup) bool {
			return group.Title == title
		})
		if i < 0 {
			log.Fatalf("directive group %q not found", title)
		}

		for u := range groups[i].Directives {
			if _, ok := pages[u]; !ok && !slices.Contains(ignoredPages, u) {
				pages[u] = nil
			}
		}
	}
	status := 0
	for _, u := range slices.Sorted(maps.Keys(pages)) {
		var missing []directiveSection
		for _, section := range findDirectiveSections(u) {
			if !slices.ContainsFunc(section.anchors, func(anchor string) bool { return slices.Contains(pages[u], anchor) }) {
				missing = append(missing, section)
			}
		}
		if len(missing) == 0 {
			continue
		}

		status = 1
		reason := "missing sections"
		if len(pages[u]) == 0 {
			reason = "not in config"
		}
		fmt.Printf("%s: %s\n", u, reason)
		for _, section := range missing {
			title := "(no section)"
			if len(section.anchors) > 0 {
				title = section.anchors[0]
			}
			fmt.Printf("\t%s: %s\n", title, strings.Join(section.directives, ", "))
		}
	}
	return status
}

type directiveSection struct {
	anchors    []string
	directives []string
}

func findDirectiveSections(url string) []directiveSection {
	doc, err := goquery.NewDocumentFromReader(common.Read(url))
	if err != nil {
		log.Fatalf("failed to create document: %v", err)
	}

	var sections []directiveSection
	doc.Find("dl.variablelist > dt").Each(func(i int, s *goquery.Selection) {
		names := common.DirectiveNames(s.Text())
		if len(names) == 0 {
			return
		}

		var anchors []string
		s.ParentsFiltered(".refsect1, .refsect2, .refsect3").Each(func(i int, s *goquery.Selection) {
			anchors = append(anchors, s.ChildrenFiltered("h2, h3, h4").AttrOr("id", ""))
		})
		j := slices.IndexFunc(sections, func(section directiveSection) bool {
			return slices.Equal(section.anchors, anchors)
		})
		if j < 0 {
			j = len(sections)
			sections = append(sections, directiveSection{anchors: anchors})
		}
		sections[j].directives = append(sections[j].directives, names...)
	})
	return sections
}

func collectAnchors(node *yaml.Node, pages map[string][]string) {
	if node.Kind == yaml.ScalarNode && strings.HasPrefix(node.Value, "https://") {
		u := common.ParseURL(node.Value)
		anchor := u.Fragment
		u.Fragment = ""
		pages[u.String()] = append(pages[u.String()], anchor)
	}
	for _, child := range node.Content {
		collectAnchors(child, pages)
	}
}
