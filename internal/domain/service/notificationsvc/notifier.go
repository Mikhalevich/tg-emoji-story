package notificationsvc

import (
	"context"

	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/msginfo"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/usecase/preparegame"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/usecase/question"
)

var (
	_ preparegame.NotificationService = (*Service)(nil)
	_ question.NotificationService    = (*Service)(nil)
)

type Sender interface {
	SendMessage(ctx context.Context, msg msginfo.Message) error
}

type MarkdownEscaper interface {
	EscapeMarkdown(s string) string
}

type Service struct {
	sender  Sender
	escaper MarkdownEscaper
}

func New(
	sender Sender,
	escaper MarkdownEscaper,
) *Service {
	return &Service{
		sender:  sender,
		escaper: escaper,
	}
}
