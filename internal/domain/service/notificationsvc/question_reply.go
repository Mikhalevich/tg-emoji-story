package notificationsvc

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/msginfo"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/promt"
)

func (s *Service) QuestionReply(
	ctx context.Context,
	chatID msginfo.ChatID,
	resp promt.Response,
) error {
	msgType, msg := s.makeQuestionReplyMsg(resp)

	if err := s.sender.SendMessage(
		ctx,
		msginfo.Message{
			ChatID: chatID,
			Type:   msgType,
			Text:   msg,
		},
	); err != nil {
		return fmt.Errorf("send message: %w", err)
	}

	return nil
}

func (s *Service) makeQuestionReplyMsg(
	resp promt.Response,
) (msginfo.MessageType, string) {
	switch resp.Status {
	case promt.StatusStart:
		return msginfo.MessageTypePlain, resp.EmojiStory

	case promt.StatusError:
		return msginfo.MessageTypePlain, resp.ErrorDescription

	case promt.StatusWrong, promt.StatusHint:
		return msginfo.MessageTypePlain, resp.Message

	case promt.StatusEnd:
		return msginfo.MessageTypeMarkdown, fmt.Sprintf(
			"%s\n*%s* \\(%s\\)",
			s.escaper.EscapeMarkdown(resp.Description),
			s.escaper.EscapeMarkdown(resp.ShowSecret),
			s.escaper.EscapeMarkdown(resp.ShowCategory),
		)
	}

	return msginfo.MessageTypePlain, "invalid message"
}
