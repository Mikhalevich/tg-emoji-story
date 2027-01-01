package pggame

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"

	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/game"
	"github.com/Mikhalevich/tg-emoji-story/internal/domain/model/perror"
)

func (p *PgGame) UpdateGameStatus(
	ctx context.Context,
	gameID game.ID,
	newStatus game.Status,
	prevStatus game.Status,
) error {
	var (
		query = `
			UPDATE game SET
				status = :new_status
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
			"new_status":  newStatus.String(),
			"id":          gameID.String(),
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
