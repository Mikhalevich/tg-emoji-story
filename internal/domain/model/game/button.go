package game

import (
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/button"
)

func StartButton() button.Button {
	return button.MustCreateButton(
		"Start Game",
		button.OperationStartGame,
		button.WithDeleteAfterProcess(),
	)
}
