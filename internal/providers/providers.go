package providers

import "strings"

// Provider describes an SMTP preset and its official App Password setup guide.
type Provider struct {
	ID             string
	Label          string
	Host           string
	Port           int
	TLSPolicy      string
	AppPasswordURL string
	LinkLabel      string
	Steps          []string
	Hint           string
}

// Catalog returns the built-in SMTP provider presets in display order.
func Catalog() []Provider {
	return []Provider{
		{
			ID:             "gmail",
			Label:          "Gmail",
			Host:           "smtp.gmail.com",
			Port:           587,
			TLSPolicy:      "mandatory",
			AppPasswordURL: "https://myaccount.google.com/apppasswords",
			LinkLabel:      "Get Gmail App Password",
			Steps: []string{
				"Enable 2-Step Verification on your Google Account if it isn't on yet.",
				"Click the link below, name the app (e.g. Auto-Email), and click Create.",
				"Paste the 16-character password here — spaces are removed automatically.",
			},
			Hint: "Use your full @gmail.com address as Username and From.",
		},
		{
			ID:             "outlook",
			Label:          "Outlook",
			Host:           "smtp.office365.com",
			Port:           587,
			TLSPolicy:      "mandatory",
			AppPasswordURL: "https://account.live.com/proofs/manage/additional",
			LinkLabel:      "Open Microsoft Security",
			Steps: []string{
				"Turn on two-step verification in Microsoft Account security.",
				"Select 'Create a new app password' under App passwords.",
				"Paste the generated password into the App Password field below.",
			},
			Hint: "Works for Outlook.com, Hotmail, Live, and Microsoft 365.",
		},
		{
			ID:             "yahoo",
			Label:          "Yahoo",
			Host:           "smtp.mail.yahoo.com",
			Port:           587,
			TLSPolicy:      "mandatory",
			AppPasswordURL: "https://login.yahoo.com/account/security",
			LinkLabel:      "Get Yahoo App Password",
			Steps: []string{
				"Open Yahoo Account Security using the link below.",
				"Click 'Generate app password' and choose 'Other App'.",
				"Copy the password and paste it into the field below.",
			},
			Hint: "Use your full @yahoo.com address as Username and From.",
		},
		{
			ID:             "icloud",
			Label:          "iCloud",
			Host:           "smtp.mail.me.com",
			Port:           587,
			TLSPolicy:      "mandatory",
			AppPasswordURL: "https://account.apple.com/account/manage",
			LinkLabel:      "Open Apple Account",
			Steps: []string{
				"Sign in at account.apple.com and go to Sign-In and Security.",
				"Choose 'App-Specific Passwords' and generate a new password.",
				"Paste the generated xxxx-xxxx-xxxx-xxxx code below.",
			},
			Hint: "Use your full iCloud / Apple ID email as Username.",
		},
		{
			ID:             "fastmail",
			Label:          "Fastmail",
			Host:           "smtp.fastmail.com",
			Port:           587,
			TLSPolicy:      "mandatory",
			AppPasswordURL: "https://app.fastmail.com/settings/security/tokens",
			LinkLabel:      "Create Fastmail App Password",
			Steps: []string{
				"Open Settings > Privacy & Security > Integrations > App passwords.",
				"Create a new password with SMTP access enabled.",
				"Paste the generated password below.",
			},
			Hint: "Fastmail requires a dedicated app password for SMTP.",
		},
		{
			ID:             "zoho",
			Label:          "Zoho",
			Host:           "smtp.zoho.com",
			Port:           587,
			TLSPolicy:      "mandatory",
			AppPasswordURL: "https://accounts.zoho.com/home#security/app_password",
			LinkLabel:      "Get Zoho App Password",
			Steps: []string{
				"Open Zoho Security > App Passwords using the link below.",
				"Click 'Generate New Password' and name it Auto-Email.",
				"Paste the password here.",
			},
			Hint: "EU accounts use smtp.zoho.eu; India accounts use smtp.zoho.in.",
		},
		{
			ID:        "custom",
			Label:     "Custom",
			Host:      "",
			Port:      587,
			TLSPolicy: "mandatory",
			Steps: []string{
				"Enter your mail server's SMTP hostname and port (usually 587 for STARTTLS).",
				"Provide your SMTP username, sender address, and password or API token.",
				"Click 'Test Connection' to verify everything before sending.",
			},
			Hint: "Works with Mailgun, SendGrid, Postmark, AWS SES, Proton Bridge, or self-hosted SMTP.",
		},
	}
}

// ByID finds a provider preset by ID, returning the custom preset if not found.
func ByID(id string) Provider {
	target := strings.ToLower(strings.TrimSpace(id))
	list := Catalog()
	for _, p := range list {
		if p.ID == target {
			return p
		}
	}
	return list[len(list)-1]
}

// Detect infers the matching provider preset from an SMTP hostname.
func Detect(host string) Provider {
	h := strings.ToLower(strings.TrimSpace(host))
	for _, p := range Catalog() {
		if p.Host != "" && strings.EqualFold(p.Host, h) {
			return p
		}
	}
	switch {
	case strings.Contains(h, "gmail") || strings.Contains(h, "googlemail"):
		return ByID("gmail")
	case strings.Contains(h, "office365") || strings.Contains(h, "outlook") || strings.Contains(h, "hotmail"):
		return ByID("outlook")
	case strings.Contains(h, "yahoo"):
		return ByID("yahoo")
	case strings.Contains(h, "me.com") || strings.Contains(h, "icloud"):
		return ByID("icloud")
	case strings.Contains(h, "fastmail"):
		return ByID("fastmail")
	case strings.Contains(h, "zoho"):
		return ByID("zoho")
	default:
		return ByID("custom")
	}
}
