package deeplink

import (
	"net/url"
	"testing"
	"time"
)

func TestRecruitMailPostsLinkBuild(t *testing.T) {
	taipei := time.FixedZone("Asia/Taipei", 8*60*60)
	sentOn := time.Date(2026, 12, 15, 22, 30, 0, 0, taipei)
	const recruiter = "3f2a9c1e-0b7d-4e55-9a61-2c8d4f0e7b13"

	cases := []struct {
		name         string
		platform     Platform
		mailType     string
		recruiterID  string
		wantBase     string
		wantDeepLink string
		wantWebLink  string
	}{
		{"apen daily", PlatformApen, "daily_recommend", "", "https://apen.penpeer.co/sJck",
			"apen://posts/?mail_type=daily_recommend&sent_on=2026-12-15",
			"https://www.a-pen.co/posts?mail_type=daily_recommend&sent_on=2026-12-15"},
		{"phar weekly", PlatformPhar, "weekly_digest", "", "https://phar.penpeer.co/9db5",
			"phar://posts/?mail_type=weekly_digest&sent_on=2026-12-15",
			"https://phar-web.penpeer.co/posts?mail_type=weekly_digest&sent_on=2026-12-15"},
		{"nurse recruiter", PlatformNurse, "recruiter_digest", recruiter, "https://nurse.penpeer.co/cLnc",
			"nstation://posts/?mail_type=recruiter_digest&sent_on=2026-12-15&recruiter_id=" + recruiter,
			"https://nurse-web.penpeer.co/posts?mail_type=recruiter_digest&sent_on=2026-12-15&recruiter_id=" + recruiter},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := NewRecruitMailPostsLink(tc.platform, tc.mailType, sentOn, tc.recruiterID).Build()
			if err != nil {
				t.Fatalf("Build() error: %v", err)
			}
			u, err := url.Parse(raw)
			if err != nil {
				t.Fatalf("url.Parse(%q) error: %v", raw, err)
			}
			if gotBase := u.Scheme + "://" + u.Host + u.Path; gotBase != tc.wantBase {
				t.Errorf("base URL = %q, want %q", gotBase, tc.wantBase)
			}
			assertQueryParams(t, u.Query(), map[string]string{
				"c":                 "付費職缺發給適合用戶",
				"pid":               "Email",
				"af_xp":             "email",
				"deep_link_value":   tc.wantDeepLink,
				"af_dp":             tc.wantDeepLink,
				"af_web_dp":         tc.wantWebLink,
				"af_force_deeplink": "true",
			})
		})
	}
}

func TestRecruitMailPostsLinkUsesTheSentOnLocation(t *testing.T) {
	taipei := time.FixedZone("Asia/Taipei", 8*60*60)
	sentOn := time.Date(2026, 12, 16, 0, 30, 0, 0, taipei)

	raw, err := NewRecruitMailPostsLink(PlatformApen, "daily_recommend", sentOn, "").Build()
	if err != nil {
		t.Fatalf("Build() error: %v", err)
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("url.Parse(%q) error: %v", raw, err)
	}
	if got, want := u.Query().Get("af_dp"), "apen://posts/?mail_type=daily_recommend&sent_on=2026-12-16"; got != want {
		t.Errorf("af_dp = %q, want %q", got, want)
	}
}

func TestRecruitMailPostsLinkRejectsBadInput(t *testing.T) {
	sentOn := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	cases := map[string]Deeplink{
		"unknown platform": NewRecruitMailPostsLink(Platform(99), "daily_recommend", sentOn, ""),
		"empty mail type":  NewRecruitMailPostsLink(PlatformApen, "", sentOn, ""),
		"zero sent on":     NewRecruitMailPostsLink(PlatformApen, "daily_recommend", time.Time{}, ""),
		"invalid base URL": NewRecruitMailPostsLink(registerTemporaryPlatform(t, PlatformConfig{BaseURL: "://missing-scheme", URLScheme: "example://"}), "daily_recommend", sentOn, ""),
	}
	for name, link := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := link.Build(); err == nil {
				t.Fatal("Build() error = nil, want an error")
			}
		})
	}
}
