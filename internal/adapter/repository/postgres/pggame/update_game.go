package pggame

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"

	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/game"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/perror"
)

func (p *PgGame) UpdateGame(
	ctx context.Context,
	updatedGame game.Game,
	prevStatus game.Status,
) error {
	var (
		query = `
			UPDATE game SET
				status = :status,
				secret = :secret,
				category = :category
			WHERE
				id = :id AND
				status = :prev_status
		`
	)

	res, err := sqlx.NamedExecContext(
		ctx,
		p.transactor.ExtContext(ctx),
		query,
		map[string]any{
			"status":      updatedGame.Status.String(),
			"secret":      updatedGame.Secret,
			"category":    updatedGame.Category,
			"id":          updatedGame.ID.String(),
			"prev_status": prevStatus.String(),
		},
	)

	if err != nil {
		return fmt.Errorf("query exec: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}

	if affected == 0 {
		//nolint:wrapcheck
		return perror.NoRowsUpdated()
	}

	return nil
}
