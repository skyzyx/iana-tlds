//go:build realistic

// Writes JSON to stdout from the ICANN section of the Public Suffix
// List. Run with: go run -tags realistic tlds-realistic.go
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"golang.org/x/net/idna"
)

const (
	listURL   = "https://publicsuffix.org/list/public_suffix_list.dat"
	endMarker = "// ===END ICANN DOMAINS==="
	timeout   = 30 * time.Second
)

var (
	// ErrListFetch indicates the Public Suffix List could not be downloaded.
	ErrListFetch = errors.New("failed to download the Public Suffix List")

	// ErrEndMarkerMissing indicates the end of the ICANN section was not
	// found in the downloaded list.
	ErrEndMarkerMissing = errors.New("end of the ICANN section was not found in the list")
)

func main() {
	err := run()
	if err != nil {
		log.Fatal(err)
	}
}

// run downloads the list, extracts the ICANN suffixes, and writes the JSON
// output file.
func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	body, err := fetch(ctx)
	if err != nil {
		return fmt.Errorf("failed to get the list: %w", err)
	}

	tlds, err := parseICANN(body)

	closeErr := body.Close()

	if err != nil {
		return fmt.Errorf("failed to parse the list: %w", err)
	}

	if closeErr != nil {
		return fmt.Errorf("failed to close the download: %w", closeErr)
	}

	b, err := json.MarshalIndent(tlds, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to encode JSON: %w", err)
	}

	_, err = os.Stdout.Write(append(b, '\n'))
	if err != nil {
		return fmt.Errorf("failed to write to stdout: %w", err)
	}

	return nil
}

// fetch starts the download of the Public Suffix List. The caller must close
// the returned body.
func fetch(ctx context.Context) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, listURL, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrListFetch, err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrListFetch, err)
	}

	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close() // lint:allow_unhandled

		return nil, fmt.Errorf("%w: %s", ErrListFetch, resp.Status)
	}

	return resp.Body, nil
}

// alternateForm returns the punycode (xn--) form of a Unicode suffix, or the
// Unicode form of a punycode suffix. Plain ASCII suffixes are returned as-is.
func alternateForm(suffix string) (string, error) {
	profile := idna.New()

	if strings.Contains(suffix, "xn--") {
		u, err := profile.ToUnicode(suffix)
		if err != nil {
			return "", fmt.Errorf("failed to convert to Unicode: %w", err)
		}

		return u, nil
	}

	a, err := profile.ToASCII(suffix)
	if err != nil {
		return "", fmt.Errorf("failed to convert to punycode: %w", err)
	}

	return a, nil
}

// parseICANN reads the list up to the end-of-ICANN marker and returns the
// sorted, de-duplicated suffixes with any leading "*." removed. Each suffix
// is included in both its Unicode and punycode (xn--) forms. Comments and
// exception rules (beginning with "!") are skipped.
func parseICANN(r io.Reader) ([]string, error) {
	seen := map[string]struct{}{}
	foundEnd := false

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == endMarker {
			foundEnd = true

			break
		}

		if line == "" || strings.HasPrefix(line, "//") || strings.HasPrefix(line, "!") {
			continue
		}

		suffix := strings.ToLower(strings.TrimPrefix(line, "*."))

		seen[suffix] = struct{}{}

		alt, altErr := alternateForm(suffix)
		if altErr != nil {
			return nil, fmt.Errorf("failed to convert %q: %w", suffix, altErr)
		}

		seen[alt] = struct{}{}
	}

	scanErr := scanner.Err()
	if scanErr != nil {
		return nil, fmt.Errorf("failed to read the list: %w", scanErr)
	}

	if !foundEnd {
		return nil, ErrEndMarkerMissing
	}

	tlds := make([]string, 0, len(seen))
	for s := range seen {
		tlds = append(tlds, s)
	}

	slices.Sort(tlds)

	return tlds, nil
}
