package deeplink

import (
	"net/url"
	"testing"
)

func TestAnnualRecapShareLinkBuild(t *testing.T) {
	const landing = "https://www.a-pen.co/annual-recap/2026/shares/AbCdEfGhIjKlMnOpQrStUv"

	raw, err := NewAnnualRecapShareLink(PlatformApen, "post-1", landing).Build()
	if err != nil {
		t.Fatalf("Build() error: %v", err)
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("url.Parse(%q) error: %v", raw, err)
	}
	if got := u.Scheme + "://" + u.Host + u.Path; got != "https://apen.penpeer.co/sJck" {
		t.Errorf("base URL = %q", got)
	}
	want := url.Values{
		"c":                 {"annual_recap_2026"},
		"af_xp":             {"custom"},
		"deep_link_value":   {"apen://posts/post-1"},
		"af_dp":             {"apen://posts/post-1"},
		"af_force_deeplink": {"true"},
		"af_ios_url":        {landing},
		"af_android_url":    {landing},
		"af_web_dp":         {landing},
	}
	got := u.Query()
	if len(got) != len(want) {
		t.Errorf("query has %d keys, want %d: %v", len(got), len(want), got)
	}
	for key, val := range want {
		if len(got[key]) != 1 || got[key][0] != val[0] {
			t.Errorf("query %q = %v, want %v", key, got[key], val)
		}
	}
}

func TestAnnualRecapShareLinkIsDeterministic(t *testing.T) {
	a, _ := NewAnnualRecapShareLink(PlatformApen, "p", "https://x.test/s/abc").Build()
	b, _ := NewAnnualRecapShareLink(PlatformApen, "p", "https://x.test/s/abc").Build()
	if a != b || a == "" {
		t.Fatalf("same inputs built %q and %q", a, b)
	}
}

func TestAnnualRecapShareLinkRejectsBadInput(t *testing.T) {
	cases := map[string][2]string{
		"empty post id":    {"", "https://x.test/s/abc"},
		"empty landing":    {"p", ""},
		"relative landing": {"p", "/s/abc"},
		"non-http landing": {"p", "ftp://x.test/s/abc"},
	}
	if _, err := NewAnnualRecapShareLink(Platform(999), "p", "https://x.test/s/abc").Build(); err == nil {
		t.Error("unknown platform: Build() error = nil")
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := NewAnnualRecapShareLink(PlatformApen, in[0], in[1]).Build(); err == nil {
				t.Fatal("Build() error = nil")
			}
		})
	}
}

func TestAnnualRecapShareLinkEscapesPostID(t *testing.T) {
	raw, err := NewAnnualRecapShareLink(PlatformApen, "a/b?c#d", "https://x.test/s/abc").Build()
	if err != nil {
		t.Fatalf("Build() error: %v", err)
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("url.Parse(%q) error: %v", raw, err)
	}
	const want = "apen://posts/a%2Fb%3Fc%23d"
	for _, key := range []string{"deep_link_value", "af_dp"} {
		if got := u.Query().Get(key); got != want {
			t.Errorf("query %q = %q, want %q", key, got, want)
		}
	}
}
