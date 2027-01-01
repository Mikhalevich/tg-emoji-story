package tghandler

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tgbot"

	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/button"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/msginfo"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/perror"
)

func (t *TGHandler) DefaultCallbackQuery(
	ctx context.Context,
	msg tgbot.Message,
	operations tgbot.Operations,
) error {
	if msg.Data == "" {
		return nil
	}

	btn, err := t.buttonProvider.GetButton(ctx, button.IDFromString(msg.Data))
	if err != nil {
		if perror.IsType(err, perror.TypeNotFound) {
			operations.SendMessage(ctx, msg.ChatID, "Button expired")

			return nil
		}

		return fmt.Errorf("get button: %w", err)
	}

	hndlr, ok := t.cbHanlers[btn.Operation]
	if !ok {
		return fmt.Errorf("invalid operation %v", btn.Operation)
	}

	if err := hndlr(ctx, msg, btn); err != nil {
		return fmt.Errorf("process cb handler: %w", err)
	}

	if btn.IsDeleteAfterProcess {
		operations.DeleteMessage(ctx, msg.ChatID, msg.MessageID)
	}

	return nil
}

func (t *TGHandler) cbStartGame(
	ctx context.Context,
	msg tgbot.Message,
	btn *button.Button,
) error {
	if err := t.startGameUsecase.StartGame(
		ctx,
		msginfo.ChatIDFromInt64(msg.ChatID),
	); err != nil {
		return fmt.Errorf("start game: %w", err)
	}

	return nil
}
