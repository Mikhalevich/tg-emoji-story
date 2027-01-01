package pggame

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"

	"github.com/Mikhalevich/tg-emoji-story/internal/adapter/repository/postgres/pggame/internal/model"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/game"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/msginfo"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/perror"
)

func (p *PgGame) GetGameByStatusAndChatID(
	ctx context.Context,
	chatID msginfo.ChatID,
	statuses ...game.Status,
) (game.Game, error) {
	if len(statuses) == 0 {
		return game.Game{}, fmt.Errorf("empty statuses")
	}

	var (
		query = `
			SELECT
				id,
				chat_id,
				status,
				secret,
				category
			FROM
				game
			WHERE
				chat_id = ? AND
				status IN (?)
		`

		dbGame model.Game
		trx    = p.transactor.ExtContext(ctx)
	)

	query, args, err := sqlx.In(query, chatID, statuses)
	if err != nil {
		return game.Game{}, fmt.Errorf("prepare in statement: %w", err)
	}

	if err := sqlx.GetContext(
		ctx,
		trx,
		&dbGame,
		trx.Rebind(query),
		args...,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			//nolint:wrapcheck
			return game.Game{}, perror.NotFound("game not found")
		}

		return game.Game{}, fmt.Errorf("get context: %w", err)
	}

	return dbGame.ToDom(), nil
}
