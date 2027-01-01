package startgame

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/msginfo"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/promt"
)

type GameService interface {
	Start(
		ctx context.Context,
		chatID msginfo.ChatID,
	) (promt.Response, error)
}

type NotificationService interface {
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

func (u *Usecase) StartGame(
	ctx context.Context,
	chatID msginfo.ChatID,
) error {
	resp, err := u.gameService.Start(ctx, chatID)
	if err != nil {
		return fmt.Errorf("game service start: %w", err)
	}

	if err := u.notificationService.QuestionReply(
		ctx,
		chatID,
		resp,
	); err != nil {
		return fmt.Errorf("start game notification: %w", err)
	}

	return nil
}
