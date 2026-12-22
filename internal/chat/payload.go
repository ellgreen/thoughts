package chat

import (
	"fmt"
	"strings"
)

const (
	// maxItems keeps a message under Slack's 50 blocks and Teams' 28 KB.
	maxItems = 20
	maxText  = 300
)

func (m Message) shown() (items []Item, more string) {
	if len(m.Items) <= maxItems {
		return m.Items, ""
	}
	return m.Items[:maxItems], fmt.Sprintf("And %d more.", len(m.Items)-maxItems)
}

func clip(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > maxText {
		return string(r[:maxText-1]) + "…"
	}
	return s
}

type slackMessage struct {
	Text   string       `json:"text"`
	Blocks []slackBlock `json:"blocks"`
}

type slackBlock struct {
	Type string    `json:"type"`
	Text slackText `json:"text"`
}

type slackText struct {
	Type     string `json:"type"`
	Text     string `json:"text"`
	Verbatim bool   `json:"verbatim"`
}

// Every Slack mention and link is written <like this>, so escaping the
// brackets is what stops <!channel> in an action from calling everyone.
var slackEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

func slackSafe(s string) string { return slackEscaper.Replace(clip(s)) }

func slackSection(text string) slackBlock {
	// Without verbatim, Slack also links bare names such as #general.
	return slackBlock{Type: "section", Text: slackText{Type: "mrkdwn", Text: text, Verbatim: true}}
}

func slackPayload(m Message) slackMessage {
	head := "*" + slackSafe(m.Title) + "*"
	if m.Intro != "" {
		head += "\n" + slackSafe(m.Intro)
	}
	out := slackMessage{Text: slackSafe(m.Title), Blocks: []slackBlock{slackSection(head)}}
	items, more := m.shown()
	for _, it := range items {
		text := "• " + slackSafe(it.What)
		if it.Detail != "" {
			text += "\n" + slackSafe(it.Detail)
		}
		out.Blocks = append(out.Blocks, slackSection(text))
	}
	if more != "" {
		out.Blocks = append(out.Blocks, slackSection(more))
	}
	if m.LinkURL != "" {
		out.Blocks = append(out.Blocks, slackSection("<"+slackEscaper.Replace(m.LinkURL)+"|"+slackSafe(m.LinkText)+">"))
	}
	return out
}

type teamsMessage struct {
	Type        string            `json:"type"`
	Attachments []teamsAttachment `json:"attachments"`
}

type teamsAttachment struct {
	ContentType string    `json:"contentType"`
	ContentURL  *string   `json:"contentUrl"`
	Content     teamsCard `json:"content"`
}

type teamsCard struct {
	Schema  string        `json:"$schema"`
	Type    string        `json:"type"`
	Version string        `json:"version"`
	Body    []teamsText   `json:"body"`
	Actions []teamsAction `json:"actions,omitempty"`
}

type teamsText struct {
	Type    string     `json:"type"`
	Spacing string     `json:"spacing,omitempty"`
	Inlines []teamsRun `json:"inlines"`
}

type teamsRun struct {
	Type     string `json:"type"`
	Text     string `json:"text"`
	Weight   string `json:"weight,omitempty"`
	Size     string `json:"size,omitempty"`
	IsSubtle bool   `json:"isSubtle,omitempty"`
}

type teamsAction struct {
	Type  string `json:"type"`
	Title string `json:"title"`
	URL   string `json:"url"`
}

// A TextBlock reads Markdown, which would let an action carry a disguised
// link. A TextRun is only ever text. Mentions need msteams.entities, which
// is never sent.
func teamsLine(run teamsRun, spacing string) teamsText {
	run.Type = "TextRun"
	run.Text = clip(run.Text)
	return teamsText{Type: "RichTextBlock", Spacing: spacing, Inlines: []teamsRun{run}}
}

func teamsPayload(m Message) teamsMessage {
	card := teamsCard{Schema: "http://adaptivecards.io/schemas/adaptive-card.json", Type: "AdaptiveCard", Version: "1.2",
		Body: []teamsText{teamsLine(teamsRun{Text: m.Title, Weight: "Bolder", Size: "Medium"}, "")}}
	if m.Intro != "" {
		card.Body = append(card.Body, teamsLine(teamsRun{Text: m.Intro}, "Small"))
	}
	items, more := m.shown()
	for _, it := range items {
		card.Body = append(card.Body, teamsLine(teamsRun{Text: it.What, Weight: "Bolder"}, "Medium"))
		if it.Detail != "" {
			card.Body = append(card.Body, teamsLine(teamsRun{Text: it.Detail, IsSubtle: true}, "None"))
		}
	}
	if more != "" {
		card.Body = append(card.Body, teamsLine(teamsRun{Text: more}, "Medium"))
	}
	if m.LinkURL != "" {
		card.Actions = []teamsAction{{Type: "Action.OpenUrl", Title: m.LinkText, URL: m.LinkURL}}
	}
	return teamsMessage{Type: "message", Attachments: []teamsAttachment{{ContentType: "application/vnd.microsoft.card.adaptive", Content: card}}}
}
