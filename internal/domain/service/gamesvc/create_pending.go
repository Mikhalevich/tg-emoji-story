package gamesvc

import (
	"context"
	"fmt"
	"uuid"

	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/game"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/msginfo"
)

func (s *Service) CreatePending(
	ctx context.Context,
	chatID msginfo.ChatID,
) error {
	if err := s.repository.CreateGame(
		ctx,
		game.Game{
			ID:     game.IDFromString(uuid.NewV7().String()),
			ChatID: chatID,
			Status: game.StatusPending,
		},
	); err != nil {
		return fmt.Errorf("create game: %w", err)
	}

	return nil
}
