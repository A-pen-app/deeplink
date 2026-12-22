package deeplink

import (
	"net/url"
	"testing"
)

const quickJoinCode = "3f2b8c1e-5d4a-4e6f-9a7b-0c1d2e3f4a5b"

func TestQuickJoinLinkBuild(t *testing.T) {
	const landing = "https://www.a-pen.co/quick-join?code=" + quickJoinCode
	for name, tc := range map[string]struct {
		kind     InvitationType
		deeplink string
	}{
		"exclusive": {InvitationTypeID, "apen://login/?type=0&code=" + quickJoinCode},
		"roster":    {InvitationTypeRoster, "apen://login/?type=2&code=" + quickJoinCode},
		"open":      {InvitationTypeOpen, "apen://login/?type=3&code=" + quickJoinCode},
	} {
		t.Run(name, func(t *testing.T) {
			link, err := NewQuickJoinLink(tc.kind, quickJoinCode)
			if err != nil {
				t.Fatal(err)
			}
			raw, err := link.Build()
			if err != nil {
				t.Fatal(err)
			}
			u, err := url.Parse(raw)
			if err != nil {
				t.Fatal(err)
			}
			if got := u.Scheme + "://" + u.Host + u.Path; got != "https://apen.penpeer.co/sJck" {
				t.Errorf("base URL = %q", got)
			}
			want := map[string]string{
				"af_xp":             "custom",
				"pid":               "Apen_dev",
				"c":                 "share_and_join",
				"deep_link_value":   tc.deeplink,
				"af_dp":             tc.deeplink,
				"af_force_deeplink": "true",
				"af_ios_url":        landing,
				"af_android_url":    landing,
				"af_web_dp":         landing,
			}
			got := u.Query()
			if len(got) != len(want) {
				t.Errorf("query has %d keys, want %d: %v", len(got), len(want), got)
			}
			for key, value := range want {
				if got.Get(key) != value {
					t.Errorf("query %q = %q, want %q", key, got.Get(key), value)
				}
			}
		})
	}
}

func TestQuickJoinLinkRejectsBadInput(t *testing.T) {
	for name, tc := range map[string]struct {
		kind InvitationType
		code string
	}{
		"referral type": {InvitationTypeCode, quickJoinCode},
		"unknown type":  {InvitationType(4), quickJoinCode},
		"empty code":    {InvitationTypeOpen, ""},
		"not a uuid":    {InvitationTypeOpen, "abc123"},
	} {
		if _, err := NewQuickJoinLink(tc.kind, tc.code); err == nil {
			t.Errorf("%s: error = nil", name)
		}
	}
}

func TestShareJoinLinkKeepsItsURL(t *testing.T) {
	link, err := NewShareJoinLink(PlatformApen, quickJoinCode)
	if err != nil {
		t.Fatal(err)
	}
	got, err := link.Build()
	if err != nil {
		t.Fatal(err)
	}
	const want = "https://apen.penpeer.co/sJck?af_dp=apen%3A%2F%2Flogin%2F%3Ftype%3D0%26code%3D" + quickJoinCode +
		"&af_force_deeplink=true&af_xp=custom&c=share_and_join&deep_link_value=apen%3A%2F%2Flogin%2F%3Ftype%3D0%26code%3D" + quickJoinCode + "&pid=Apen_dev"
	if got != want {
		t.Errorf("url = %q\nwant  %q", got, want)
	}
}
