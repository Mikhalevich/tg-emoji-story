package tghandler

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tgbot"

	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/msginfo"
)

func (t *TGHandler) PrepareGame(
	ctx context.Context,
	msg tgbot.Message,
	operations tgbot.Operations,
) error {
	if err := t.prepareGameUsecase.PrepareGame(
		ctx,
		msginfo.ChatIDFromInt64(msg.ChatID),
	); err != nil {
		return fmt.Errorf("prepare game: %w", err)
	}

	return nil
}
