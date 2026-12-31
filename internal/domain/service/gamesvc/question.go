package gamesvc

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/game"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/msginfo"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/promt"
)

func (s *Service) Question(
	ctx context.Context,
	chatID msginfo.ChatID,
	question string,
) (promt.Response, game.Game, error) {
	currGame, err := s.repository.GetActiveGameByChatID(ctx, chatID)
	if err != nil {
		return promt.Response{}, game.Game{}, fmt.Errorf("get active game by chat_id: %w", err)
	}

	msgs, err := s.repository.GetMessages(ctx, currGame.ID)
	if err != nil {
		return promt.Response{}, game.Game{}, fmt.Errorf("get game messages: %w", err)
	}

	msgs = append(msgs, question)

	resp, rawResp, err := s.responseFromLLM(ctx, msgs)
	if err != nil {
		return promt.Response{}, game.Game{}, fmt.Errorf("response from llm: %w", err)
	}

	if err := s.transator.Transaction(ctx, func(ctx context.Context) error {
		if err := s.repository.AddMessages(
			ctx,
			currGame.ID,
			[]string{question, rawResp},
		); err != nil {
			return fmt.Errorf("add game messages: %w", err)
		}

		if resp.Status == promt.StatusEnd {
			if err := s.repository.CompleteGame(
				ctx,
				currGame.ID,
				game.StatusCompleted,
			); err != nil {
				return fmt.Errorf("complete game: %w", err)
			}
		}

		return nil
	}); err != nil {
		return promt.Response{}, game.Game{}, fmt.Errorf("transaction: %w", err)
	}

	return resp, currGame, nil
}
