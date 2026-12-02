package main

import (
	"reflect"
	"testing"
)

// The pages below are trimmed copies of docs.slack.dev markdown sources.
const methodPage = "---\n" +
	"title: \"conversations.history API method\"\n" +
	"url: \"https://docs.slack.dev/reference/methods/conversations.history\"\n" +
	"subtype: \"method\"\n" +
	"method_name: \"conversations.history\"\n" +
	"http_method: \"GET\"\n" +
	"rate_limit: \"t3\"\n" +
	"scopes:\n" +
	"  bot: [\"groups:history\", \"channels:history\"]\n" +
	"---\n\n" +
	"# conversations.history method\n\n## Facts {#facts}\n\n**Scopes**\n\nBot token:\n\n" +
	"[`channels:history`](https://docs.slack.dev/reference/scopes/channels.history.md)[`groups:history`](https://docs.slack.dev/reference/scopes/groups.history.md)\n\n" +
	"User token:\n\n[`channels:history`](https://docs.slack.dev/reference/scopes/channels.history.md)\n\n" +
	"**Content types**\n\n## Arguments {#arguments}\n\n### Required arguments\n\n" +
	"**`token`**`string`Required\n\nAuthentication token.\n\n**`channel`**`string`Required\n\nID.\n\n" +
	"### Optional arguments\n\n**`cursor`**`string`Optional\n\nPaging.\n\n**`blocks`**Optional\n\nJSON.\n\n## Usage info\n\n**`ignored`**`string`Required\n"

const deprecatedPage = "---\nsubtype: \"method\"\nmethod_name: \"files.upload\"\nhttp_method: \"POST\"\n---\n\n" +
	"The `files.upload` API method has been deprecated.\n\n## Facts\n"

const eventPage = "---\nsubtype: \"event\"\nevent_name: \"app_mention\"\nsummary: \"Mentions\"\nscopes:\n  - \"app_mentions.read\"\napis:\n  - \"Events\"\n---\n"

const scopePage = "---\nsubtype: \"scope\"\nscope_name: \"chat:write\"\ntoken_types:\n  - \"Bot\"\n  - \"User\"\n---\n"

func TestExtract(t *testing.T) {
	t.Parallel()
	got := Extract(map[string]string{
		"methods/conversations.history": methodPage,
		"methods/files.upload":          deprecatedPage,
		"events/app_mention":            eventPage,
		"events/message/bot_message":    "---\nsubtype: \"event\"\n---\n",
		"scopes/chat.write":             scopePage,
		"methods/broken":                "no front matter",
	})
	want := Docs{
		Methods: []Method{
			{
				Name: "conversations.history", HTTPMethod: "GET", RateLimit: "t3",
				Scopes: map[string][]string{"bot": {"channels:history", "groups:history"}, "user": {"channels:history"}},
				Args: []Arg{
					{Name: "token", Type: "string", Required: true},
					{Name: "channel", Type: "string", Required: true},
					{Name: "cursor", Type: "string"},
					{Name: "blocks"},
				},
				URL: "https://docs.slack.dev/reference/methods/conversations.history",
			},
			{Name: "files.upload", HTTPMethod: "POST", Deprecated: true},
		},
		Events: []Event{
			{Name: "app_mention", Scopes: []string{"app_mentions.read"}, APIs: []string{"Events"}, Summary: "Mentions"},
			{Name: "message", Subtype: "bot_message"},
		},
		Scopes: []Scope{{Name: "chat:write", TokenTypes: []string{"Bot", "User"}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Extract() =\n%+v\nwant\n%+v", got, want)
	}
}

func TestReferenceURLs(t *testing.T) {
	t.Parallel()
	sitemap := `<url><loc>https://docs.slack.dev/reference/methods/b</loc></url>` +
		`<url><loc>https://docs.slack.dev/reference/methods/a</loc></url>` +
		`<url><loc>https://docs.slack.dev/reference/methods/a</loc></url>` +
		`<url><loc>https://docs.slack.dev/changelog/x</loc></url>`
	want := []string{"https://docs.slack.dev/reference/methods/a", "https://docs.slack.dev/reference/methods/b"}
	if got := referenceURLs(sitemap); !reflect.DeepEqual(got, want) {
		t.Fatalf("referenceURLs() = %v", got)
	}
}
