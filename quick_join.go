package deeplink

import (
	"fmt"
	"net/url"
)

func NewQuickJoinLink(invitationType InvitationType, code string) (Deeplink, error) {
	switch invitationType {
	case InvitationTypeID, InvitationTypeRoster, InvitationTypeOpen:
	default:
		return nil, fmt.Errorf("quick join link: unsupported invitation type %d", invitationType)
	}
	if !isValidUUID(code) {
		return nil, fmt.Errorf("quick join link: invalid UUID format: %q", code)
	}
	return &QuickJoinLink{invitationType: invitationType, code: code}, nil
}

type QuickJoinLink struct {
	invitationType InvitationType
	code           string
}

func (l *QuickJoinLink) Build() (string, error) {
	config := PlatformConfigs[PlatformApen]

	baseURL, err := url.Parse(config.BaseURL)
	if err != nil {
		return "", fmt.Errorf("invalid base URL: %w", err)
	}

	deeplinkURL := config.URLScheme + fmt.Sprintf(string(LoginValue), l.invitationType, l.code)
	landingURL := config.WebBaseURL + "/quick-join?code=" + l.code

	params := url.Values{}
	params.Add("af_xp", "custom")
	params.Add("pid", config.Name+"_dev")
	params.Add("c", string(ShareJoinCampaign))
	params.Add("deep_link_value", deeplinkURL)
	params.Add("af_dp", deeplinkURL)
	params.Add("af_force_deeplink", "true")
	params.Add("af_ios_url", landingURL)
	params.Add("af_android_url", landingURL)
	params.Add("af_web_dp", landingURL)

	baseURL.RawQuery = params.Encode()
	return baseURL.String(), nil
}
