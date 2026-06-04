package dbHelper

import (
	"backend/database"
	"context"

	"github.com/google/uuid"
)

func CompleteInnings(
	ctx context.Context,
	inningID uuid.UUID,
) error {

	query := `
UPDATE innings
SET status = 'completed',
updated_at = NOW()
WHERE id = $1
`

	_, err := database.DB.Exec(
		ctx,
		query,
		inningID,
	)

	return err
}
