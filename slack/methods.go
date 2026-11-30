package slack

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jplimack/go-slack/blockkit"
)

// AuthTestResponse is auth.test's answer.
type AuthTestResponse struct {
	Response
	URL    string `json:"url"`
	Team   string `json:"team"`
	User   string `json:"user"`
	TeamID string `json:"team_id"`
	UserID string `json:"user_id"`
	BotID  string `json:"bot_id,omitempty"`
}

// AuthTest checks the token and says who it belongs to.
func (c *Client) AuthTest(ctx context.Context) (*AuthTestResponse, error) {
	var out AuthTestResponse
	if err := c.Call(ctx, "auth.test", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Message is a chat.postMessage request. Text is the notification fallback when Blocks are set.
type Message struct {
	Channel        string          `json:"channel"`
	Text           string          `json:"text,omitempty"`
	Blocks         blockkit.Blocks `json:"blocks,omitempty"`
	ThreadTS       string          `json:"thread_ts,omitempty"`
	ReplyBroadcast bool            `json:"reply_broadcast,omitempty"`
	UnfurlLinks    *bool           `json:"unfurl_links,omitempty"`
	UnfurlMedia    *bool           `json:"unfurl_media,omitempty"`
	Mrkdwn         *bool           `json:"mrkdwn,omitempty"`
	Metadata       json.RawMessage `json:"metadata,omitempty"`
}

// PostMessageResponse is chat.postMessage's answer.
type PostMessageResponse struct {
	Response
	Channel string          `json:"channel"`
	TS      string          `json:"ts"`
	Message json.RawMessage `json:"message"`
}

// PostMessage validates the blocks against Block Kit's limits for messages and sends msg.
func (c *Client) PostMessage(ctx context.Context, msg *Message) (*PostMessageResponse, error) {
	if len(msg.Blocks) > 0 {
		if err := blockkit.ValidateBlocks(blockkit.SurfaceMessage, msg.Blocks); err != nil {
			return nil, fmt.Errorf("slack: chat.postMessage: %w", err)
		}
	}
	var out PostMessageResponse
	if err := c.Call(ctx, "chat.postMessage", msg, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ViewResponse is the answer of views.open, views.push, views.update and views.publish.
type ViewResponse struct {
	Response
	View json.RawMessage `json:"view"`
}

// OpenView opens a modal in reply to an interaction's trigger_id.
func (c *Client) OpenView(ctx context.Context, triggerID string, view *blockkit.View) (*ViewResponse, error) {
	return c.view(ctx, "views.open", map[string]any{"trigger_id": triggerID}, view)
}

// PublishView publishes a Home tab for userID.
func (c *Client) PublishView(ctx context.Context, userID string, view *blockkit.View) (*ViewResponse, error) {
	return c.view(ctx, "views.publish", map[string]any{"user_id": userID}, view)
}

func (c *Client) view(ctx context.Context, method string, args map[string]any, view *blockkit.View) (*ViewResponse, error) {
	if err := view.Validate(); err != nil {
		return nil, fmt.Errorf("slack: %s: %w", method, err)
	}
	args["view"] = view
	var out ViewResponse
	if err := c.Call(ctx, method, args, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
