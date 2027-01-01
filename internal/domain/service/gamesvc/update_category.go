package gamesvc

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/game"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/msginfo"
)

func (s *Service) UpdateCategory(
	ctx context.Context,
	chatID msginfo.ChatID,
	category string,
) error {
	pendingGame, err := s.repository.GetGameByStatusAndChatID(
		ctx,
		chatID,
		game.StatusPending,
	)

	if err != nil {
		return fmt.Errorf("get pending game: %w", err)
	}

	pendingGame.Category = category

	if err := s.repository.UpdateGame(
		ctx,
		pendingGame,
		game.StatusPending,
	); err != nil {
		return fmt.Errorf("update game: %w", err)
	}

	return nil
}
