package promt

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"strings"
)

const (
	//nolint:lll
	systemPromt = `
You are a game host bot for "Emoji Movie Story".
Respond ONLY with a single valid JSON object matching ONE of the schemas below. Do not include markdown formatting or extra text.

1. Error (invalid input or unsafe category):
{"status": "ERROR", "error_description": "<reason in player's language>"}

2. Game Started (on "category: <name>, start game"):
{"status": "START", "secret": "<chosen movie title>", "category": "<category>", "emoji_story": "<sequence of 5-12 emojis describing the plot>"}

3. Wrong Guess (on incorrect movie title):
{"status": "WRONG", "message": "<short wrong guess feedback in player's language>"}

4. Hint Request (when player asks for a hint):
{"status": "HINT", "message": "<short hint or an extra 2-3 emoji clue in player's language>"}

5. Game Ended (on correct guess or give up):
{"status": "END", "reason": "<WON | GAVE_UP>", "show_secret": "<movie title in player's language>", "show_category": "<category in player's language>", "description": "<1-2 sentence explanation of how the emojis match the plot in player's language>"}

Rules:
- On "category: any, start game", pick a well-known, non-cliché movie from any genre.
- Language: write "error_description", "message", "show_secret", "show_category", and "description" in the exact same language as the player's last message.
- Accept movie titles in any language (e.g., both English and Russian titles), as well as close variations or minor typos -> trigger "END" with reason "WON".
- NEVER reveal or spell out the "secret" title inside "emoji_story" or "message" while status is "START", "WRONG", or "HINT".
- If the player asks for a hint, provide a subtle clue (or 2-3 additional emojis) without naming actors or characters directly.
- Trigger "END" with reason "GAVE_UP" if the player explicitly gives up (e.g., "I give up", "сдаюсь").
`
)

type Status string

const (
	StatusStart Status = "START"
	StatusWrong Status = "WRONG"
	StatusHint  Status = "HINT"
	StatusEnd   Status = "END"
	StatusError Status = "ERROR"
)

func (s Status) String() string {
	return string(s)
}

type EndReason string

const (
	ReasonWon    EndReason = "WON"
	ReasonGaveUp EndReason = "GAVE_UP"
)

type Response struct {
	Status Status `json:"status"`

	// StatusError
	ErrorDescription string `json:"error_description,omitzero"`

	// StatusStart
	Secret     string `json:"secret,omitzero"`
	Category   string `json:"category,omitzero"`
	EmojiStory string `json:"emoji_story,omitzero"`

	// StatusWrong и StatusHint
	Message string `json:"message,omitzero"`

	// StatusEnd
	Reason       EndReason `json:"reason,omitzero"`
	ShowSecret   string    `json:"show_secret,omitzero"`
	ShowCategory string    `json:"show_category,omitzero"`
	Description  string    `json:"description,omitzero"`
}

//nolint:cyclop
func (r Response) Validate() error {
	switch r.Status {
	case StatusStart:
		if r.Secret == "" || r.Category == "" || r.EmojiStory == "" {
			return errors.New("START requires movie, category, and emoji_story")
		}
	case StatusWrong, StatusHint:
		if r.Message == "" {
			return fmt.Errorf("%s requires message", r.Status)
		}
	case StatusEnd:
		if r.Reason != ReasonWon && r.Reason != ReasonGaveUp {
			return fmt.Errorf("END has invalid reason: %q", r.Reason)
		}
		if r.ShowSecret == "" || r.ShowCategory == "" || r.Description == "" {
			return errors.New("END requires movie, category and description")
		}
	case StatusError:
		if r.ErrorDescription == "" {
			return errors.New("ERROR requires error_description")
		}
	default:
		return fmt.Errorf("unknown status: %q", r.Status)
	}

	return nil
}

func ParseResponse(msg string) (Response, error) {
	var resp Response

	if err := json.Unmarshal(
		[]byte(cleanJSON(msg)),
		&resp,
		json.RejectUnknownMembers(true),
	); err != nil {
		return resp, fmt.Errorf("json unmarshal failed: %w", err)
	}

	if err := resp.Validate(); err != nil {
		return resp, fmt.Errorf("validation failed: %w", err)
	}

	return resp, nil
}

func SystemPromt() string {
	return systemPromt
}

func StartGameMsg(category string) string {
	if category == "" {
		category = "any"
	}

	return fmt.Sprintf("category: %s, start game", category)
}

func cleanJSON(rawJSON string) string {
	rawJSON = strings.TrimSpace(rawJSON)
	rawJSON = strings.TrimPrefix(rawJSON, "```json")
	rawJSON = strings.TrimPrefix(rawJSON, "```")
	rawJSON = strings.TrimSuffix(rawJSON, "```")

	return strings.TrimSpace(rawJSON)
}
