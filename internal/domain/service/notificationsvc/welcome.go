package notificationsvc

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/msginfo"
)

const (
	welcomeMsg = `Welcome to Emoji Movie Story! 🎥🍿
I will tell you the plot of a famous movie using only emojis — your job is to guess the title!
How to play:
1. Choose a movie category (or go with Any for a random pick).
2. Read the emoji sequence and type your guess in English or your native language.
3. Stuck? Ask for a hint or type give up to reveal the answer and see how the emojis match the story.
Ready? Pick a category to begin!
`
)

func (s *Service) Welcome(
	ctx context.Context,
	chatID msginfo.ChatID,
) error {
	if err := s.sender.SendMessage(
		ctx,
		msginfo.Message{
			ChatID: chatID,
			Type:   msginfo.MessageTypePlain,
			Text:   welcomeMsg,
		},
	); err != nil {
		return fmt.Errorf("send message: %w", err)
	}

	return nil
}
