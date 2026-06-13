package utils

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

type ParsedURL struct {
	Platform  string
	ProductID string
	URL       string
}

var (
	amazonRegex   = regexp.MustCompile(`/(?:dp|gp/product)/([A-Z0-9]{10})`)
	flipkartRegex = regexp.MustCompile(`/p/([a-z0-9]+)`)
	meeshoRegex   = regexp.MustCompile(`/([a-z0-9-]+)/p/([a-zA-Z0-9]+)`)
	snapdealRegex = regexp.MustCompile(`/product/[^/]+/(\d+)`)
)

func ParseProductURL(rawURL string) (*ParsedURL, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}

	host := strings.ToLower(u.Host)

	switch {
	case strings.Contains(host, "amazon.in") || strings.Contains(host, "amazon.com"):
		matches := amazonRegex.FindStringSubmatch(u.Path)
		if len(matches) < 2 {
			return nil, fmt.Errorf("could not extract ASIN from Amazon URL")
		}
		return &ParsedURL{Platform: "amazon", ProductID: matches[1], URL: rawURL}, nil

	case strings.Contains(host, "flipkart.com"):
		matches := flipkartRegex.FindStringSubmatch(u.Path)
		if len(matches) < 2 {
			return nil, fmt.Errorf("could not extract product ID from Flipkart URL")
		}
		return &ParsedURL{Platform: "flipkart", ProductID: matches[1], URL: rawURL}, nil

	case strings.Contains(host, "meesho.com"):
		matches := meeshoRegex.FindStringSubmatch(u.Path)
		if len(matches) < 3 {
			return nil, fmt.Errorf("could not extract product ID from Meesho URL")
		}
		return &ParsedURL{Platform: "meesho", ProductID: matches[2], URL: rawURL}, nil

	case strings.Contains(host, "myntra.com"):
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		if len(parts) == 0 {
			return nil, fmt.Errorf("could not extract product ID from Myntra URL")
		}
		productID := parts[len(parts)-1]
		return &ParsedURL{Platform: "myntra", ProductID: productID, URL: rawURL}, nil

	case strings.Contains(host, "snapdeal.com"):
		matches := snapdealRegex.FindStringSubmatch(u.Path)
		if len(matches) < 2 {
			return nil, fmt.Errorf("could not extract product ID from Snapdeal URL")
		}
		return &ParsedURL{Platform: "snapdeal", ProductID: matches[1], URL: rawURL}, nil

	default:
		return nil, fmt.Errorf("unsupported platform: %s", host)
	}
}
