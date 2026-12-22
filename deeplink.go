package deeplink

import (
	"regexp"
)

type Deeplink interface {
	Build() (string, error)
}

type Platform int

const (
	PlatformApen Platform = iota
	PlatformPhar
	PlatformNurse
)

type PlatformConfig struct {
	BaseURL    string
	URLScheme  string
	Name       string
	WebBaseURL string
}

var PlatformConfigs = map[Platform]PlatformConfig{
	PlatformApen:  {BaseURL: "https://apen.penpeer.co/sJck", URLScheme: "apen://", Name: "Apen", WebBaseURL: "https://www.a-pen.co"},
	PlatformPhar:  {BaseURL: "https://phar.penpeer.co/9db5", URLScheme: "phar://", Name: "Phar", WebBaseURL: "https://phar-web.penpeer.co"},
	PlatformNurse: {BaseURL: "https://nurse.penpeer.co/cLnc", URLScheme: "nstation://", Name: "Nurse", WebBaseURL: "https://nurse-web.penpeer.co"},
}

type DeeplinkType int

const (
	ShareJoin DeeplinkType = iota
	SpecialtyPost
	Referral
	MeetupAttend
)

type DeeplinkCampaign string

const (
	ShareJoinCampaign                   DeeplinkCampaign = "share_and_join"
	SpecialtyCampaign                   DeeplinkCampaign = "專科專區"
	ReferralCampaign                    DeeplinkCampaign = "referral"
	MeetupAttendCampaign                DeeplinkCampaign = "活動"
	SharePostCampaign                   DeeplinkCampaign = "share"
	ResumeReceiveCampaign               DeeplinkCampaign = "收到履歷"
	ResumeReadCampaign                  DeeplinkCampaign = "查閱履歷"
	BusinessCardSentCampaign            DeeplinkCampaign = "先聊再投_求職者投遞名片"
	RecruitNewPostCampaign              DeeplinkCampaign = "付費職缺發給適合用戶"
	HireSubscriptionPauseReminderCampgn DeeplinkCampaign = "暫停功能_n天前通知"
	HireSubscriptionAutoResumedCampaign DeeplinkCampaign = "暫停功能_恢復後通知"
	ShareThreadCampaign                 DeeplinkCampaign = "share_thread"
	ShareShortVideoCampaign             DeeplinkCampaign = "share_short_video"
	ActivityPostCampaign                DeeplinkCampaign = "活動貼文"
	TipReceivedCampaign                 DeeplinkCampaign = "收到打賞"
	EndorsementInvitationCampaign       DeeplinkCampaign = "share_profile"
	AnnualRecap2026Campaign             DeeplinkCampaign = "annual_recap_2026"
)

type DeeplinkValue string

const (
	LoginValue                  DeeplinkValue = "login/?type=%v&code=%s"
	PostValue                   DeeplinkValue = "posts/%s"
	RewardValue                 DeeplinkValue = "shop/wallet_history/?tab=%s"
	MissionsValue               DeeplinkValue = "missions/mission_list"
	MeetupAttendValue           DeeplinkValue = "meetups/%s"
	HireChatValue               DeeplinkValue = "recruit_chats/%s"
	SubscriptionManagementValue DeeplinkValue = "subscriptions_management?category=hire&type=manual"
	HomeValue                   DeeplinkValue = "tabs/home/hot"
	AIShareValue                DeeplinkValue = "ai/chat/share/%s"
	ShortVideoValue             DeeplinkValue = "short_videos/%s"
	EndorsementValue            DeeplinkValue = "profiles/%s/endorsement"
	MailPostsValue              DeeplinkValue = "posts/?%s"
)

func isValidUUID(s string) bool {
	matched, _ := regexp.MatchString(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`, s)
	return matched
}

func isValid6DigitCode(s string) bool {
	matched, _ := regexp.MatchString(`^[A-Za-z0-9]{6}$`, s)
	return matched
}

type InvitationType int

const (
	InvitationTypeID InvitationType = iota
	InvitationTypeCode
	InvitationTypeRoster
	InvitationTypeOpen
)
