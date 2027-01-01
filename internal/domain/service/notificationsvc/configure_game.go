package notificationsvc

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/button"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/game"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/msginfo"
)

func (s *Service) ConfigureGame(
	ctx context.Context,
	chatID msginfo.ChatID,
) error {
	if err := s.sender.SendMessage(
		ctx,
		msginfo.Message{
			ChatID: chatID,
			Type:   msginfo.MessageTypePlain,
			Text:   "Configure new game.\nSend a message to peek a category.",
			Buttons: []button.ButtonRow{
				button.Row(game.StartButton()),
			},
		},
	); err != nil {
		return fmt.Errorf("send message: %w", err)
	}

	return nil
}
