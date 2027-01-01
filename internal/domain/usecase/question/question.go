package question

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/game"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/msginfo"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/perror"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/promt"
)

type GameService interface {
	GetActiveGame(
		ctx context.Context,
		chatID msginfo.ChatID,
	) (game.Game, error)
	UpdateCategory(
		ctx context.Context,
		chatID msginfo.ChatID,
		category string,
	) error
	Question(
		ctx context.Context,
		chatID msginfo.ChatID,
		question string,
	) (promt.Response, error)
}

type NotificationService interface {
	GameCategoryUpdated(
		ctx context.Context,
		chatID msginfo.ChatID,
		category string,
	) error
	QuestionReply(
		ctx context.Context,
		chatID msginfo.ChatID,
		resp promt.Response,
	) error
}

type Usecase struct {
	gameService         GameService
	notificationService NotificationService
}

func New(
	gameService GameService,
	notificationService NotificationService,
) *Usecase {
	return &Usecase{
		gameService:         gameService,
		notificationService: notificationService,
	}
}

func (u *Usecase) Question(
	ctx context.Context,
	chatID msginfo.ChatID,
	question string,
) error {
	activeGame, err := u.gameService.GetActiveGame(ctx, chatID)
	if err != nil {
		return fmt.Errorf("get active game: %w", err)
	}

	switch activeGame.Status {
	case game.StatusPending:
		return u.setCategory(ctx, chatID, question)

	case game.StatusInProgress:
		return u.processQuestion(ctx, chatID, question)

	case game.StatusCompleted:
		fallthrough

	default:
		//nolint:wrapcheck
		return perror.InvalidStatus("invalid game status")
	}
}

func (u *Usecase) setCategory(
	ctx context.Context,
	chatID msginfo.ChatID,
	category string,
) error {
	if err := u.gameService.UpdateCategory(
		ctx,
		chatID,
		category,
	); err != nil {
		return fmt.Errorf("update game category: %w", err)
	}

	if err := u.notificationService.GameCategoryUpdated(
		ctx,
		chatID,
		category,
	); err != nil {
		return fmt.Errorf("category updated notification: %w", err)
	}

	return nil
}

func (u *Usecase) processQuestion(
	ctx context.Context,
	chatID msginfo.ChatID,
	question string,
) error {
	reply, err := u.gameService.Question(ctx, chatID, question)
	if err != nil {
		return fmt.Errorf("qustion: %w", err)
	}

	if err := u.notificationService.QuestionReply(
		ctx,
		chatID,
		reply,
	); err != nil {
		return fmt.Errorf("question reply: %w", err)
	}

	return nil
}
