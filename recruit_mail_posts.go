package deeplink

import (
	"errors"
	"fmt"
	"net/url"
	"time"
)

// NewRecruitMailPostsLink is the 職缺信總頁面 link in a recruit digest mail: the
// page that lists every job the mail sent. sentOn is formatted in its own
// location, so pass the Asia/Taipei day the mail went out. recruiterID is
// added only when it is not empty, which is the recruiter digest.
func NewRecruitMailPostsLink(platform Platform, mailType string, sentOn time.Time, recruiterID string) Deeplink {
	return &recruitMailPostsLink{platform: platform, mailType: mailType, sentOn: sentOn, recruiterID: recruiterID}
}

type recruitMailPostsLink struct {
	platform    Platform
	mailType    string
	sentOn      time.Time
	recruiterID string
}

func (l *recruitMailPostsLink) Build() (string, error) {
	config, ok := PlatformConfigs[l.platform]
	if !ok {
		return "", fmt.Errorf("unknown platform %d", l.platform)
	}
	if l.mailType == "" {
		return "", errors.New("empty mail type")
	}
	if l.sentOn.IsZero() {
		return "", errors.New("zero sent-on day")
	}

	baseURL, err := url.Parse(config.BaseURL)
	if err != nil {
		return "", fmt.Errorf("invalid base URL: %w", err)
	}

	// mail_type goes first: the iOS app routes on the first query name.
	query := "mail_type=" + url.QueryEscape(l.mailType) + "&sent_on=" + l.sentOn.Format(time.DateOnly)
	if l.recruiterID != "" {
		query += "&recruiter_id=" + url.QueryEscape(l.recruiterID)
	}
	deeplinkURL := config.URLScheme + fmt.Sprintf(string(MailPostsValue), query)

	params := url.Values{}
	params.Add("af_xp", "email")
	params.Add("pid", "Email")
	params.Add("c", string(RecruitNewPostCampaign))
	params.Add("deep_link_value", deeplinkURL)
	params.Add("af_dp", deeplinkURL)
	params.Add("af_force_deeplink", "true")
	if config.WebBaseURL != "" {
		params.Add("af_web_dp", config.WebBaseURL+"/posts?"+query)
	}

	baseURL.RawQuery = params.Encode()
	return baseURL.String(), nil
}
