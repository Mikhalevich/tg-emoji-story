package gamesvc

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/game"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/msginfo"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/promt"
)

func (s *Service) Start(
	ctx context.Context,
	chatID msginfo.ChatID,
) (promt.Response, error) {
	currGame, err := s.repository.GetGameByStatusAndChatID(
		ctx,
		chatID,
		game.StatusPending,
	)

	if err != nil {
		return promt.Response{}, fmt.Errorf("get pending game: %w", err)
	}

	//nolint:mnd
	msgs := make([]string, 0, 2)
	msgs = append(msgs, promt.StartGameMsg(currGame.Category))

	resp, rawResp, err := s.responseFromLLM(ctx, msgs)
	if err != nil {
		return promt.Response{}, fmt.Errorf("response from llm: %w", err)
	}

	if resp.Status != promt.StatusStart {
		return promt.Response{}, fmt.Errorf("invalid respose for start game: %q", resp.Status.String())
	}

	msgs = append(msgs, rawResp)

	if err := s.transator.Transaction(ctx, func(ctx context.Context) error {
		if err := s.repository.UpdateGameStatus(
			ctx,
			currGame.ID,
			game.StatusInProgress,
			game.StatusPending,
		); err != nil {
			return fmt.Errorf("create game: %w", err)
		}

		if err := s.repository.AddMessages(
			ctx,
			currGame.ID,
			msgs,
		); err != nil {
			return fmt.Errorf("add game messages: %w", err)
		}

		return nil
	}); err != nil {
		return promt.Response{}, fmt.Errorf("transaction: %w", err)
	}

	return resp, nil
}

func (s *Service) responseFromLLM(
	ctx context.Context,
	msgs []string,
) (promt.Response, string, error) {
	rawContent, err := s.llm.Content(
		ctx,
		promt.SystemPromt(),
		msgs,
	)

	if err != nil {
		return promt.Response{}, "", fmt.Errorf("llm content: %w", err)
	}

	resp, err := promt.ParseResponse(rawContent)
	if err != nil {
		return promt.Response{}, "", fmt.Errorf("game started response: %w", err)
	}

	if err := resp.Validate(); err != nil {
		return promt.Response{}, "", fmt.Errorf("validate response: %w", err)
	}

	return resp, rawContent, nil
}
