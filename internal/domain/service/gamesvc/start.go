package gamesvc

import (
	"context"
	"fmt"
	"uuid"

	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/game"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/msginfo"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/perror"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/promt"
)

func (s *Service) Start(
	ctx context.Context,
	chatID msginfo.ChatID,
) (promt.Response, game.Game, error) {
	if s.isGameAlreadyExists(ctx, chatID) {
		//nolint:wrapcheck
		return promt.Response{}, game.Game{}, perror.AlreadyExists("game already started")
	}

	//nolint:mnd
	msgs := make([]string, 0, 2)
	msgs = append(msgs, promt.StartGameMsg(""))

	resp, rawResp, err := s.responseFromLLM(ctx, msgs)
	if err != nil {
		return promt.Response{}, game.Game{}, fmt.Errorf("response from llm: %w", err)
	}

	if resp.Status != promt.StatusStart {
		return promt.Response{}, game.Game{}, fmt.Errorf("invalid respose for start game: %q", resp.Status.String())
	}

	msgs = append(msgs, rawResp)

	newGame := game.Game{
		ID:       game.IDFromString(uuid.NewV7().String()),
		ChatID:   chatID,
		Status:   game.StatusInProgress,
		Secret:   resp.Movie,
		Category: resp.Category,
	}

	if err := s.transator.Transaction(ctx, func(ctx context.Context) error {
		if err := s.repository.CreateGame(ctx, newGame); err != nil {
			return fmt.Errorf("create game: %w", err)
		}

		if err := s.repository.AddMessages(ctx, newGame.ID, msgs); err != nil {
			return fmt.Errorf("add game messages: %w", err)
		}

		return nil
	}); err != nil {
		return promt.Response{}, game.Game{}, fmt.Errorf("transaction: %w", err)
	}

	return resp, newGame, nil
}

func (s *Service) isGameAlreadyExists(ctx context.Context, chatID msginfo.ChatID) bool {
	_, err := s.repository.GetActiveGameByChatID(ctx, chatID)
	if err != nil && perror.IsType(err, perror.TypeNotFound) {
		return false
	}

	return true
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
