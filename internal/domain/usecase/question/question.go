package question

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/game"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/msginfo"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/promt"
)

type GameService interface {
	Question(
		ctx context.Context,
		chatID msginfo.ChatID,
		question string,
	) (promt.Response, game.Game, error)
}

type NofificationService interface {
	QuestionReply(
		ctx context.Context,
		chatID msginfo.ChatID,
		resp promt.Response,
		secret string,
		category string,
	) error
}

type Usecase struct {
	gameService         GameService
	notificationService NofificationService
}

func New(
	gameService GameService,
	notificationService NofificationService,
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
	reply, currGame, err := u.gameService.Question(ctx, chatID, question)
	if err != nil {
		return fmt.Errorf("qustion: %w", err)
	}

	if err := u.notificationService.QuestionReply(
		ctx,
		chatID,
		reply,
		currGame.Secret,
		currGame.Category,
	); err != nil {
		return fmt.Errorf("question reply: %w", err)
	}

	return nil
}
