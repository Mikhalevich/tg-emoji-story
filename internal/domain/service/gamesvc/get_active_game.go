package gamesvc

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/game"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/msginfo"
)

func (s *Service) GetActiveGame(
	ctx context.Context,
	chatID msginfo.ChatID,
) (game.Game, error) {
	currGame, err := s.repository.GetGameByStatusAndChatID(
		ctx,
		chatID,
		game.StatusPending,
		game.StatusInProgress,
	)

	if err != nil {
		return game.Game{}, fmt.Errorf("get game: %w", err)
	}

	return currGame, nil
}
