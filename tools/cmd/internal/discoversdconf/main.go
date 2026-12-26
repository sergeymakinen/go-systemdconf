package main

import (
	"flag"
	"fmt"
	"log"
	"maps"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/sergeymakinen/go-systemdconf/v4/tools/cmd/internal/common"
)

func usage() {
	fmt.Fprintf(os.Stderr, "usage: discoversdconf [-bare] [-refsect refsect] [-header header] [url|config.yml]\n")
	fmt.Fprintf(os.Stderr, "fetches systemd directive pages and aggregates their content\n")
	fmt.Fprintf(os.Stderr, "with a config, reports directives it doesn't cover\n")
	os.Exit(2)
}

func main() {
	log.SetFlags(0)
	log.SetPrefix("discoversdconf: ")
	flag.Usage = usage
	bare := flag.Bool("bare", false, "")
	refsect := flag.String("refsect", "", "")
	header := flag.String("header", "", "")
	flag.Parse()
	switch flag.NArg() {
	case 0:
		overview()
	case 1:
		pathOrURL := flag.Arg(0)
		if strings.HasPrefix(pathOrURL, "http://") || strings.HasPrefix(pathOrURL, "https://") {
			config(pathOrURL, *refsect, *header, *bare)
		} else {
			os.Exit(cover(pathOrURL))
		}
	default:
		usage()
	}
}

const manURL = "https://www.freedesktop.org/software/systemd/man/"

type directiveGroup struct {
	Title      string
	Directives map[string][]string // map[url][]directive
}

func directiveGroups() []directiveGroup {
	baseURL := common.ParseURL(manURL + "systemd.directives.html")
	var dgs []directiveGroup
	for _, section := range common.FindDirectives(baseURL.String(), nil).Sections {
		dg := directiveGroup{
			Title:      section.Title,
			Directives: map[string][]string{},
		}
		for _, directive := range section.Directives {
			directive.Description.Find("a").Each(func(i int, s *goquery.Selection) {
				dirURL, err := url.Parse(s.AttrOr("href", ""))
				if err != nil {
					log.Printf("ignored directive %s (%s): %s\n", directive.Name, section.Title, err)
					return
				}

				dirURL.Fragment = ""
				dirURL = baseURL.ResolveReference(dirURL)
				dg.Directives[dirURL.String()] = append(dg.Directives[dirURL.String()], directive.Name)
			})
		}
		dgs = append(dgs, dg)
	}
	return dgs
}

func overview() {
	for _, dg := range directiveGroups() {
		fmt.Printf("\n%s\n", dg.Title)
		for _, u := range slices.Sorted(maps.Keys(dg.Directives)) {
			directives := dg.Directives[u]
			if len(directives) > 5 {
				directives = append(directives[:5:5], "…")
			}
			fmt.Printf("\t%s (%s)\n", u, strings.Join(directives, ", "))
		}
	}
}

var reSectionName = regexp.MustCompile(`\[([A-Z][\w-]*)]`)

func config(url, refsect, header string, bare bool) {
	page := common.FindDirectives(url, &common.FindDirectivesOptions{
		Refsect: refsect,
		Header:  header,
	})
	comment := fmt.Sprintf("TODO: %s", url)
	if page.Description != "" {
		comment = page.Description
	}
	code := "file.go:\n"
	if bare {
		code += fmt.Sprintf("  structs:\n    (TODO):\n      comment: %s\n      fields:", comment)
		if len(page.Sections) == 0 {
			code += "\n"
		} else if len(page.Sections) == 1 {
			code += " " + page.Sections[0].URL + "\n"
		} else {
			code += "\n"
			for _, section := range page.Sections {
				code += "        - " + section.URL + "\n"
			}
		}
	} else {
		code += fmt.Sprintf("  comment: %s\n  structs:\n", comment)
		for _, section := range page.Sections {
			sectionName := "(TODO)"
			if reSectionName.MatchString(section.Title) {
				sectionName = reSectionName.FindStringSubmatch(section.Title)[1]
			}
			code += fmt.Sprintf("    .%s:\n      comment: TODO\n      fields: %s\n", sectionName, section.URL)
		}
	}
	fmt.Print(code)
}
