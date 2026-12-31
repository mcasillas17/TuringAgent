package integrations

import (
	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
)

// provider describes one third-party service: what credential it takes, and
// what holding that credential actually allows.
//
// The grants are the honest part. A pasted credential's scope is decided
// wherever it was minted, so this catalogue does not offer scope checkboxes it
// could not enforce — it states, in the user's words, what the credential
// they are about to paste can do. Nothing here is pre-ticked because nothing
// here is optional.
type provider struct {
	kind turingv1.IntegrationProvider
	// storageKey is the stable database identity. Protobuf enum values are
	// also stable: changing support must never renumber the wire contract.
	storageKey        string
	displayName       string
	category          string
	supported         bool
	unsupportedReason string
	secretLabel       string
	secretHelp        string
	accountLabel      string
	requiresEndpoint  bool
	endpointLabel     string
	grants            []string
}

// catalogue is ordered the way it should be shown: what can be connected
// first, then what cannot, so the list does not open on a wall of refusals.
var catalogue = []provider{
	{
		kind:         turingv1.IntegrationProvider_INTEGRATION_PROVIDER_GITHUB,
		storageKey:   "github",
		displayName:  "GitHub",
		category:     "Code",
		supported:    true,
		secretLabel:  "Personal access token",
		secretHelp:   "Create a fine-grained token at github.com/settings/tokens and scope it to the repositories you want reachable.",
		accountLabel: "GitHub username",
		grants: []string{
			"Exactly what the token allows — GitHub decided that when you created it, and this app cannot narrow it afterwards.",
			"A classic token with repo scope reaches every repository your account can reach, private ones included.",
			"A fine-grained token reaches only the repositories and permissions you picked, which is why it is the one to prefer.",
		},
	},
	{
		kind:         turingv1.IntegrationProvider_INTEGRATION_PROVIDER_GOOGLE_WORKSPACE,
		storageKey:   "google_workspace",
		displayName:  "Google (Gmail)",
		category:     "Mail",
		supported:    true,
		secretLabel:  "OAuth token or user-owned OAuth JSON",
		secretHelp:   `Paste a Gmail OAuth access token, or a single-line JSON object {"client_id","client_secret","refresh_token"} from your own Google Cloud OAuth client. Turing never operates a shared OAuth broker.`,
		accountLabel: "Google account email",
		grants: []string{
			"Turing exposes Gmail read, triage, and draft tools (gmail.list_messages, gmail.get_message, gmail.create_draft); it never sends or deletes mail on your behalf. Calendar and Drive tools are not implemented.",
			"The credential's true permission ceiling is whatever OAuth scopes you granted at Google when minting it — prefer gmail.readonly or gmail.compose rather than full mailbox scope.",
			"Draft creation defaults to requiring your explicit approval, and every run using Gmail tools asks for per-run egress consent. Local revocation destroys the sealed copy here, but revoking at Google remains yours to do.",
		},
	},
	{
		kind:             turingv1.IntegrationProvider_INTEGRATION_PROVIDER_IMAP,
		storageKey:       "imap",
		displayName:      "Mail (IMAP)",
		category:         "Mail",
		supported:        true,
		requiresEndpoint: true,
		endpointLabel:    "IMAP server (host or host:port, implicit TLS port 993 default)",
		secretLabel:      "App password",
		secretHelp:       "Create an app-specific password at your mail provider. Turing connects read-only over implicit TLS (IMAPS) using EXAMINE so reading never mutates mailbox state.",
		accountLabel:     "Mailbox username or email",
		grants: []string{
			"Turing exposes read-only IMAP tools (imap.list_messages, imap.get_message) over TLS using EXAMINE; it never moves, deletes, or sends mail.",
			"An app password's true authority at your mail provider is typically full mailbox access — Turing cannot narrow what the provider allows.",
			"Every run using IMAP tools requires per-run egress consent to your IMAP server host. Local revocation destroys the sealed copy here, but deleting the app password at your provider remains yours to do.",
		},
	},
	{
		kind:             turingv1.IntegrationProvider_INTEGRATION_PROVIDER_CALDAV,
		storageKey:       "caldav",
		displayName:      "Calendar (CalDAV)",
		category:         "Calendar",
		supported:        true,
		requiresEndpoint: true,
		endpointLabel:    "CalDAV HTTPS URL or host (for example https://caldav.fastmail.com or caldav.icloud.com)",
		secretLabel:      "App password or OAuth bearer token",
		secretHelp:       `Create an app-specific password at your calendar provider, or paste a user-owned OAuth JSON / bearer token. Turing connects strictly over HTTPS with ETag concurrency checks.`,
		accountLabel:     "CalDAV username or email",
		grants: []string{
			"Turing exposes CalDAV calendar and event tools (caldav.list_calendars, caldav.list_events, caldav.get_event, caldav.create_event, caldav.update_event, caldav.delete_event) over HTTPS.",
			"Calendar writes (create, update, delete) default to requiring your explicit approval with ETag precondition checks and argument-bound previews; ETag conflicts fail safely without overwriting concurrent edits.",
			"Private events (CLASS:PRIVATE / CLASS:CONFIDENTIAL) are restricted to local_only sensitivity and withheld from remote-model runs. Every run using CalDAV tools requires per-run egress consent to your CalDAV server host. Local revocation destroys the sealed copy and stops sync immediately, but revoking the credential at your calendar provider remains yours to do.",
		},
	},
	{
		kind:         turingv1.IntegrationProvider_INTEGRATION_PROVIDER_NOTION,
		storageKey:   "notion",
		displayName:  "Notion",
		category:     "Notes",
		supported:    true,
		secretLabel:  "Internal integration token or user-owned OAuth token",
		secretHelp:   "Create an internal integration at notion.so/profile/integrations (or register your own OAuth client below) and explicitly share only the pages or databases you want reachable.",
		accountLabel: "Notion workspace name",
		grants: []string{
			"Turing exposes Notion tools (notion.search, notion.get_page, notion.create_page, notion.update_page, notion.append_blocks) strictly bounded by the pages and databases you explicitly shared with your Notion integration.",
			"Notion enforces page sharing server-side so unshared pages remain unreachable. Retrieved Notion text is framed as untrusted data and can never promote itself into memory or authorize tool calls.",
			"Page mutations (create, update, append) default to requiring your explicit approval with argument-bound previews, and every run using Notion tools asks for per-run egress consent to https://api.notion.com. Local revocation destroys the sealed copy and stops sync immediately, but revoking the integration token at Notion remains yours to do.",
		},
	},
	{
		kind:              turingv1.IntegrationProvider_INTEGRATION_PROVIDER_MICROSOFT_365,
		storageKey:        "microsoft_365",
		displayName:       "Microsoft 365 / Outlook",
		category:          "Mail",
		supported:         false,
		unsupportedReason: "Microsoft 365 / Outlook account connections and tools are not implemented in TuringAgent.",
	},
	{
		kind:              turingv1.IntegrationProvider_INTEGRATION_PROVIDER_SLACK,
		storageKey:        "slack",
		displayName:       "Slack",
		category:          "Chat",
		supported:         false,
		unsupportedReason: "Slack account integration tools are not implemented in TuringAgent (Slack direct-message chat uses the separate Channel Gateway).",
	},
}

func lookupProvider(kind turingv1.IntegrationProvider) (provider, bool) {
	for _, candidate := range catalogue {
		if candidate.kind == kind {
			return candidate, true
		}
	}
	return provider{}, false
}

// providerByStorageKey maps a stored row back to its descriptor. A row written
// by a newer build with a provider this one has never heard of is reported as
// unknown rather than guessed at.
func providerByStorageKey(key string) (provider, bool) {
	for _, candidate := range catalogue {
		if candidate.storageKey == key {
			return candidate, true
		}
	}
	return provider{}, false
}

func (p provider) descriptor() *turingv1.ProviderDescriptor {
	return &turingv1.ProviderDescriptor{
		Provider:          p.kind,
		DisplayName:       p.displayName,
		Category:          p.category,
		Supported:         p.supported,
		UnsupportedReason: p.unsupportedReason,
		SecretLabel:       p.secretLabel,
		SecretHelp:        p.secretHelp,
		AccountLabel:      p.accountLabel,
		RequiresEndpoint:  p.requiresEndpoint,
		EndpointLabel:     p.endpointLabel,
		Grants:            append([]string(nil), p.grants...),
	}
}

// providerRevokeLimit states honestly what local revocation destroys and what
// the owner still has to revoke at the external provider (INT-002 / CON-004).
func providerRevokeLimit(storageKey string) string {
	switch storageKey {
	case "github":
		return "Local revocation destroys the sealed token and stops connector sync immediately, but cannot invalidate the personal access token at GitHub; revoke it in GitHub Settings -> Developer settings."
	case "google_workspace":
		return "Local revocation destroys the sealed OAuth tokens and stops connector sync immediately, but cannot guarantee remote invalidation at Google; also remove access in Google Account -> Security -> Third-party access."
	case "imap":
		return "Local revocation destroys the sealed app password and stops connector sync immediately, but cannot delete the app password at your mail provider; delete it in your mail provider's security settings."
	case "caldav":
		return "Local revocation destroys the sealed credential and stops connector sync immediately, but cannot revoke the app password or OAuth grant at your calendar provider; delete it at your calendar provider too."
	case "notion":
		return "Local revocation destroys the sealed token and stops connector sync immediately. Notion does not offer a public token-revocation endpoint; revoke the integration or disconnect it in Notion Settings -> My connections."
	case "microsoft_365":
		return "Local revocation destroys stored client/credential material immediately; also remove app access in your Microsoft Entra / account permissions."
	case "slack":
		return "Local revocation destroys stored client/credential material immediately; also revoke the app installation in your Slack workspace settings."
	default:
		return "Local revocation destroys the sealed credential and stops connector sync immediately, but cannot revoke tokens held at the external provider."
	}
}
