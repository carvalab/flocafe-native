// Package whatsapp ports FloCafe's WhatsApp integration: settings, message
// log, send rules, templates and the linked device session. FloCafe is the
// oracle; each rule cites its file:line.
package whatsapp

import (
	"encoding/json"
	"regexp"
	"strings"
)

// AutomationSettingKey is the settings row holding the automation config
// (FloCafe shared/whatsapp-automation.ts:7).
const AutomationSettingKey = "whatsapp_automation_config"

// PlaceholderGroups lists the template tokens by group
// (FloCafe shared/whatsapp-automation.ts:9-17).
var PlaceholderGroups = map[string][]string{
	"customer": {"customer_name", "customer_phone", "visit_count", "last_visit_date", "total_spent"},
	"order":    {"bill_no", "order_date", "order_items", "total", "payment_method"},
	"loyalty":  {"points_earned", "points_balance", "points_value"},
	"store":    {"store_name", "store_phone", "feedback_link", "instagram"},
}

type safetyIn struct {
	AutoOptOutEnabled     *bool   `json:"autoOptOutEnabled"`
	QuietHoursEnabled     *bool   `json:"quietHoursEnabled"`
	QuietHoursStart       *string `json:"quietHoursStart"`
	QuietHoursEnd         *string `json:"quietHoursEnd"`
	MaxPerCustomerPerWeek *int    `json:"maxPerCustomerPerWeek"`
	FeedbackLink          *string `json:"feedbackLink"`
}

// Template is one named message body (shared/whatsapp-automation.ts:42-46).
type Template struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Body string `json:"body"`
}

// Rule is one automation trigger (shared/whatsapp-automation.ts:48-68).
type Rule struct {
	ID             string `json:"id"`
	Trigger        string `json:"trigger"`
	Enabled        bool   `json:"enabled"`
	TemplateID     string `json:"templateId"`
	DelayHours     *int   `json:"delayHours,omitempty"`
	InactiveDays   *int   `json:"inactiveDays,omitempty"`
	PointsThresh   *int   `json:"pointsThreshold,omitempty"`
	NthVisit       *int   `json:"nthVisit,omitempty"`
	RecipientPhone string `json:"recipientPhone,omitempty"`
}

// Safety is the anti-spam config (shared/whatsapp-automation.ts:70-78).
type Safety struct {
	AutoOptOutEnabled     bool   `json:"autoOptOutEnabled"`
	QuietHoursEnabled     bool   `json:"quietHoursEnabled"`
	QuietHoursStart       string `json:"quietHoursStart"`
	QuietHoursEnd         string `json:"quietHoursEnd"`
	MaxPerCustomerPerWeek int    `json:"maxPerCustomerPerWeek"`
	FeedbackLink          string `json:"feedbackLink"`
}

// Config is the stored automation config (shared/whatsapp-automation.ts:80-84).
type Config struct {
	Templates []Template `json:"templates"`
	Rules     []Rule     `json:"rules"`
	Safety    Safety     `json:"safety"`
}

func intPtr(v int) *int { return &v }

// DefaultTemplates matches DEFAULT_WHATSAPP_TEMPLATES
// (shared/whatsapp-automation.ts:81-150).
func DefaultTemplates() []Template {
	return []Template{
		{ID: "receipt", Name: "Digital Receipt", Body: strings.Join([]string{
			"Dear {customer_name},",
			"Your purchase at {store_name} has been completed.",
			"Bill #: {bill_no} ({order_date})",
			"",
			"Items:",
			"{order_items}",
			"",
			"Total: {total} ({payment_method})",
			"You have earned {points_earned} points on this purchase.",
			"Updated balance: {points_balance} ({points_value})",
			"Share feedback: {feedback_link}",
			"Reply STOP to opt out.",
		}, "\n")},
		{ID: "feedback", Name: "Feedback Request", Body: strings.Join([]string{
			"Hi {customer_name}, thank you for visiting {store_name}!",
			"We would love to hear how your order (#{bill_no}) was today.",
			"Share your feedback: {feedback_link}",
			"Follow us: {instagram}",
			"Reply STOP to opt out.",
		}, "\n")},
		{ID: "loyalty_milestone", Name: "Loyalty & Milestone Reward", Body: strings.Join([]string{
			"Congratulations {customer_name}!",
			"You have earned {points_earned} points at {store_name} and your loyalty balance is now {points_balance} points (worth {points_value}).",
			"Redeem your points on your next visit!",
			"Reply STOP to opt out.",
		}, "\n")},
		{ID: "visit_milestone", Name: "Visit Milestone Reward", Body: strings.Join([]string{
			"Thank you for {visit_count} visits to {store_name}, {customer_name}!",
			"Total spent with us: {total_spent}. Current points balance: {points_balance} ({points_value}).",
			"We appreciate your loyalty and look forward to seeing you again!",
			"Reply STOP to opt out.",
		}, "\n")},
		{ID: "birthday", Name: "Birthday Greeting", Body: strings.Join([]string{
			"Happy birthday, {customer_name}! 🎂",
			"Everyone at {store_name} wishes you a wonderful day. Stop by to celebrate with us!",
			"Reply STOP to opt out.",
		}, "\n")},
		{ID: "winback", Name: "Win-Back Reminder", Body: strings.Join([]string{
			"Hi {customer_name}, we miss you at {store_name}!",
			"Your last visit was on {last_visit_date}, and you have {points_balance} points ({points_value}) ready to use.",
			"See you soon! Contact: {store_phone}",
			"Reply STOP to opt out.",
		}, "\n")},
	}
}

// DefaultRules matches DEFAULT_WHATSAPP_RULES
// (shared/whatsapp-automation.ts:152-200).
func DefaultRules() []Rule {
	return []Rule{
		{ID: "after_payment", Trigger: "after_payment", TemplateID: "receipt"},
		{ID: "feedback_delay", Trigger: "feedback_delay", TemplateID: "feedback", DelayHours: intPtr(2)},
		{ID: "winback", Trigger: "winback", TemplateID: "winback", InactiveDays: intPtr(14)},
		{ID: "birthday", Trigger: "birthday", TemplateID: "birthday"},
		{ID: "points_threshold", Trigger: "points_threshold", TemplateID: "loyalty_milestone", PointsThresh: intPtr(100)},
		{ID: "nth_visit", Trigger: "nth_visit", TemplateID: "visit_milestone", NthVisit: intPtr(5)},
		{ID: "z_report_day_close", Trigger: "z_report_day_close", TemplateID: "receipt", RecipientPhone: ""},
	}
}

// DefaultSafety matches DEFAULT_WHATSAPP_SAFETY
// (shared/whatsapp-automation.ts:202-209).
func DefaultSafety() Safety {
	return Safety{
		AutoOptOutEnabled: true, QuietHoursEnabled: true,
		QuietHoursStart: "22:00", QuietHoursEnd: "09:00",
		MaxPerCustomerPerWeek: 5,
	}
}

// DefaultConfig matches DEFAULT_WHATSAPP_AUTOMATION_CONFIG
// (shared/whatsapp-automation.ts:211-215).
func DefaultConfig() Config {
	return Config{Templates: DefaultTemplates(), Rules: DefaultRules(), Safety: DefaultSafety()}
}

var timeHHMM = regexp.MustCompile(`^([01]\d|2[0-3]):([0-5]\d)$`)

func normalizeTime(value, fallback string) string {
	v := strings.TrimSpace(value)
	if timeHHMM.MatchString(v) {
		return v
	}
	return fallback
}

func clampInt(p *int, fallback, min, max int) int {
	if p == nil {
		return fallback
	}
	v := *p
	if v < min {
		v = min
	}
	if v > max {
		v = max
	}
	return v
}

func validTrigger(v string) bool {
	switch v {
	case "after_payment", "feedback_delay", "winback", "points_threshold", "nth_visit", "birthday", "z_report_day_close":
		return true
	}
	return false
}

func sliceRunes(s string, max int) string {
	r := []rune(s)
	if len(r) > max {
		return string(r[:max])
	}
	return s
}

// NormalizeConfig matches normalizeWhatsAppAutomationConfig
// (shared/whatsapp-automation.ts:457-585): it keeps valid templates, appends
// missing defaults, keeps one rule per trigger in default order, clamps rule
// numbers and safety values, and forces feedbackLink to https.
func NormalizeConfig(raw string) Config {
	var parsed struct {
		Templates []Template `json:"templates"`
		Rules     []Rule     `json:"rules"`
		Safety    *safetyIn  `json:"safety"`
	}
	if strings.TrimSpace(raw) != "" {
		_ = json.Unmarshal([]byte(raw), &parsed)
	}
	def := DefaultConfig()
	seen := map[string]bool{}
	var templates []Template
	for _, t := range parsed.Templates {
		id := sliceRunes(strings.TrimSpace(t.ID), 64)
		name := sliceRunes(strings.TrimSpace(t.Name), 80)
		body := sliceRunes(strings.TrimSpace(t.Body), 4000)
		if id == "" || name == "" || body == "" || seen[id] {
			continue
		}
		seen[id] = true
		templates = append(templates, Template{ID: id, Name: name, Body: body})
		if len(templates) >= 25 {
			break
		}
	}
	validTemplates := map[string]bool{}
	for _, t := range templates {
		validTemplates[t.ID] = true
	}
	for _, d := range def.Templates {
		if !seen[d.ID] {
			templates = append(templates, d)
			seen[d.ID] = true
			validTemplates[d.ID] = true
		}
	}

	byTrigger := map[string]Rule{}
	for _, r := range parsed.Rules {
		trigger := strings.TrimSpace(r.Trigger)
		if trigger == "" {
			trigger = strings.TrimSpace(r.ID)
		}
		if validTrigger(trigger) {
			if _, ok := byTrigger[trigger]; !ok {
				r.Trigger = trigger
				byTrigger[trigger] = r
			}
		}
	}
	var rules []Rule
	for _, d := range def.Rules {
		custom, ok := byTrigger[d.Trigger]
		rule := Rule{ID: d.ID, Trigger: d.Trigger, TemplateID: d.TemplateID}
		if ok {
			rule.Enabled = custom.Enabled
			if id := strings.TrimSpace(custom.TemplateID); validTemplates[id] {
				rule.TemplateID = id
			}
		}
		switch d.Trigger {
		case "feedback_delay":
			rule.DelayHours = intPtr(clampInt(custom.DelayHours, *d.DelayHours, 1, 168))
		case "winback":
			rule.InactiveDays = intPtr(clampInt(custom.InactiveDays, *d.InactiveDays, 1, 365))
		case "points_threshold":
			rule.PointsThresh = intPtr(clampInt(custom.PointsThresh, *d.PointsThresh, 1, 1000000))
		case "nth_visit":
			rule.NthVisit = intPtr(clampInt(custom.NthVisit, *d.NthVisit, 1, 1000))
		case "z_report_day_close":
			rule.RecipientPhone = sliceRunes(strings.TrimSpace(custom.RecipientPhone), 32)
		}
		rules = append(rules, rule)
	}

	safety := def.Safety
	if s := parsed.Safety; s != nil {
		if s.AutoOptOutEnabled != nil {
			safety.AutoOptOutEnabled = *s.AutoOptOutEnabled
		}
		if s.QuietHoursEnabled != nil {
			safety.QuietHoursEnabled = *s.QuietHoursEnabled
		}
		if s.QuietHoursStart != nil {
			safety.QuietHoursStart = normalizeTime(*s.QuietHoursStart, def.Safety.QuietHoursStart)
		}
		if s.QuietHoursEnd != nil {
			safety.QuietHoursEnd = normalizeTime(*s.QuietHoursEnd, def.Safety.QuietHoursEnd)
		}
		safety.MaxPerCustomerPerWeek = clampInt(s.MaxPerCustomerPerWeek, def.Safety.MaxPerCustomerPerWeek, 1, 50)
		if s.FeedbackLink != nil {
			safety.FeedbackLink = sliceRunes(strings.TrimSpace(*s.FeedbackLink), 500)
		}
	}
	// shared/whatsapp-automation.ts:555-563: only https links avoid the content filter.
	if safety.FeedbackLink != "" && !strings.HasPrefix(strings.ToLower(safety.FeedbackLink), "https://") {
		if strings.HasPrefix(strings.ToLower(safety.FeedbackLink), "http://") {
			safety.FeedbackLink = "https://" + safety.FeedbackLink[len("http://"):]
		} else if !strings.Contains(safety.FeedbackLink, "://") {
			safety.FeedbackLink = "https://" + safety.FeedbackLink
		}
	}
	return Config{Templates: templates, Rules: rules, Safety: safety}
}

var placeholderRe = regexp.MustCompile(`\{(customer_name|customer_phone|visit_count|last_visit_date|total_spent|bill_no|order_date|order_items|total|payment_method|points_earned|points_balance|points_value|store_name|store_phone|feedback_link|instagram)\}`)
var trailingSpacesRe = regexp.MustCompile(`[ \t]+\n`)
var manyNewlinesRe = regexp.MustCompile(`\n{3,}`)

// RenderTemplate is the single-pass renderer from renderWhatsAppTemplate
// (shared/whatsapp-automation.ts:373-390): values are never re-parsed.
func RenderTemplate(body string, ctx map[string]string) string {
	if body == "" {
		return ""
	}
	out := placeholderRe.ReplaceAllStringFunc(body, func(m string) string {
		return ctx[m[1:len(m)-1]]
	})
	out = trailingSpacesRe.ReplaceAllString(out, "\n")
	out = manyNewlinesRe.ReplaceAllString(out, "\n\n")
	return strings.TrimSpace(out)
}

// IsAutoOptOutText matches STOP, UNSUBSCRIBE, OPT OUT, OPTOUT
// (shared/whatsapp-automation.ts:595-603).
func IsAutoOptOutText(body string) bool {
	cleaned := strings.TrimSpace(body)
	cleaned = strings.TrimRight(cleaned, ".!,?")
	cleaned = strings.TrimSpace(cleaned)
	switch strings.ToLower(cleaned) {
	case "stop", "unsubscribe", "optout":
		return true
	}
	return regexp.MustCompile(`(?i)^opt\s*out$`).MatchString(cleaned)
}

// IsTimeWithinQuietHours checks [start, end), including overnight windows
// (shared/whatsapp-automation.ts:609-628).
func IsTimeWithinQuietHours(current, start, end string) bool {
	if !timeHHMM.MatchString(current) {
		return false
	}
	start = normalizeTime(start, "22:00")
	end = normalizeTime(end, "09:00")
	if start == end {
		return false
	}
	if start < end {
		return current >= start && (end == "23:59" || current < end)
	}
	return current >= start || current < end
}

// IsReportKind matches isReportMessageKind (main/services/whatsapp.ts:224-226).
func IsReportKind(kind string) bool {
	return kind == "z_report" || kind == "daily_sales_report"
}

// IntOr returns *p or fallback.
func IntOr(p *int, fallback int) int {
	if p == nil {
		return fallback
	}
	return *p
}

// parseBool is used by settings that store 'true'/'false' strings.
func parseBool(v string, fallback bool) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "true", "1":
		return true
	case "false", "0":
		return false
	}
	return fallback
}
