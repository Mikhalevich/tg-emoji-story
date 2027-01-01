package preparegame

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/msginfo"
)

type GameService interface {
	CreatePending(ctx context.Context, chatID msginfo.ChatID) error
}

type NotificationService interface {
	ConfigureGame(ctx context.Context, chatID msginfo.ChatID) error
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

func (u *Usecase) PrepareGame(
	ctx context.Context,
	chatID msginfo.ChatID,
) error {
	if err := u.gameService.CreatePending(ctx, chatID); err != nil {
		return fmt.Errorf("create pending game: %w", err)
	}

	if err := u.notificationService.ConfigureGame(ctx, chatID); err != nil {
		return fmt.Errorf("configure game notification: %w", err)
	}

	return nil
}
