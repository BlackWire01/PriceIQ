package services

import (
	"fmt"
	"net/url"
	"strings"
)

type AffiliateService struct {
	amazonTag    string
	flipkartID   string
}

func NewAffiliateService(amazonTag, flipkartID string) *AffiliateService {
	return &AffiliateService{
		amazonTag:  amazonTag,
		flipkartID: flipkartID,
	}
}

func (s *AffiliateService) GenerateAffiliateURL(platform, originalURL string) string {
	switch platform {
	case "amazon":
		return s.amazonAffiliateURL(originalURL)
	case "flipkart":
		return s.flipkartAffiliateURL(originalURL)
	default:
		return originalURL
	}
}

func (s *AffiliateService) amazonAffiliateURL(originalURL string) string {
	if s.amazonTag == "" {
		return originalURL
	}
	u, err := url.Parse(originalURL)
	if err != nil {
		return originalURL
	}
	q := u.Query()
	q.Set("tag", s.amazonTag)
	u.RawQuery = q.Encode()
	return u.String()
}

func (s *AffiliateService) flipkartAffiliateURL(originalURL string) string {
	if s.flipkartID == "" {
		return originalURL
	}
	if strings.Contains(originalURL, "?") {
		return fmt.Sprintf("%s&affid=%s", originalURL, s.flipkartID)
	}
	return fmt.Sprintf("%s?affid=%s", originalURL, s.flipkartID)
}
