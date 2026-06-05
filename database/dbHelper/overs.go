package dbHelper

import (
	"fmt"

	"backend/database"
)

func GetNextBallNumber(
	inningID string,
) (int, int, error) {

	var legalBalls int

	query := `
SELECT legal_balls
FROM live_match_stats
WHERE innings_id = $1
`

	err := database.DB.Get(&legalBalls, query, inningID)

	if err != nil {
		return 0, 0, err
	}

	overNumber := legalBalls / 6
	ballNumber := (legalBalls % 6) + 1

	fmt.Println(
		"OVER:",
		overNumber,
		"BALL:",
		ballNumber,
	)

	return overNumber, ballNumber, nil
}
