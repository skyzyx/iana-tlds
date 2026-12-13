// Package main is the primary application.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"regexp"
	"sort"
	"strings"

	"golang.org/x/net/idna"
)

const (
	filename = "tlds-alpha-by-domain.txt"

	// Each punycode TLD is emitted twice: once as-is, once as Unicode.
	maxFormsPerTLD = 2
)

var (
	punycodeRE = regexp.MustCompile(`(?i)xn--[a-z0-9]+`)
	puny       = idna.New()
)

func main() {
	content, err := os.ReadFile(filename)
	if err != nil {
		log.Fatal(err)
	}

	tldsRaw := strings.Split(string(content), "\n")

	tldsRaw = tldsRaw[1 : len(tldsRaw)-1]

	tlds := make([]string, 0, len(tldsRaw)*maxFormsPerTLD)

	for _, s := range tldsRaw {
		s = strings.ToLower(s)
		tlds = append(tlds, s)

		if isPunyCode(s) {
			u, e := puny.ToUnicode(s)
			if e != nil {
				log.Fatal(e)
			}

			tlds = append(tlds, u)
		}
	}

	tldsRaw = tlds

	sort.Strings(tldsRaw)

	b, err := json.MarshalIndent(tldsRaw, "", "  ")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(string(b))
}

func isPunyCode(str string) bool {
	return punycodeRE.MatchString(str)
}
