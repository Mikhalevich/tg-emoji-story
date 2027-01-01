package notificationsvc

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/button"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/game"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/msginfo"
)

func (s *Service) GameCategoryUpdated(
	ctx context.Context,
	chatID msginfo.ChatID,
	category string,
) error {
	if err := s.sender.SendMessage(
		ctx,
		msginfo.Message{
			ChatID: chatID,
			Type:   msginfo.MessageTypeMarkdown,
			Text:   fmt.Sprintf("Category: *%s*", s.escaper.EscapeMarkdown(category)),
			Buttons: []button.ButtonRow{
				button.Row(game.StartButton()),
			},
		},
	); err != nil {
		return fmt.Errorf("send message: %w", err)
	}

	return nil
}
