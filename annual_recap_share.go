package deeplink

import (
	"errors"
	"fmt"
	"net/url"
)

// NewAnnualRecapShareLink builds the destination of a user's annual recap
// share short link. With the app installed the link opens the official recap
// post; without it (mobile or desktop) it lands on landingURL, the share
// landing page of that user's share code.
//
// The short link service merges dp_* parameters only into deep_link_value,
// af_dp and af_web_dp, so the landing page must not expect an invitation code
// in its own URL on mobile.
func NewAnnualRecapShareLink(platform Platform, postID, landingURL string) Deeplink {
	return &AnnualRecapShareLink{platform: platform, postID: postID, landingURL: landingURL}
}

type AnnualRecapShareLink struct {
	platform   Platform
	postID     string
	landingURL string
}

func (l *AnnualRecapShareLink) Build() (string, error) {
	config, ok := PlatformConfigs[l.platform]
	if !ok {
		return "", fmt.Errorf("annual recap share link: unknown platform %d", l.platform)
	}
	if l.postID == "" {
		return "", errors.New("annual recap share link: empty post id")
	}
	landing, err := url.Parse(l.landingURL)
	if err != nil || (landing.Scheme != "https" && landing.Scheme != "http") || landing.Host == "" {
		return "", fmt.Errorf("annual recap share link: landing URL must be an absolute http(s) URL: %q", l.landingURL)
	}

	baseURL, err := url.Parse(config.BaseURL)
	if err != nil {
		return "", fmt.Errorf("invalid base URL: %w", err)
	}

	deeplinkURL := config.URLScheme + fmt.Sprintf(string(PostValue), url.PathEscape(l.postID))

	params := url.Values{}
	params.Add("c", string(AnnualRecap2026Campaign))
	params.Add("af_xp", "custom")
	params.Add("deep_link_value", deeplinkURL)
	params.Add("af_dp", deeplinkURL)
	params.Add("af_force_deeplink", "true")
	params.Add("af_ios_url", l.landingURL)
	params.Add("af_android_url", l.landingURL)
	params.Add("af_web_dp", l.landingURL)

	baseURL.RawQuery = params.Encode()
	return baseURL.String(), nil
}
