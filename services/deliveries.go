package services

import (
	"backend/database"
	"backend/database/dbHelper"
	"backend/models"

	"github.com/google/uuid"
)

func RecordDelivery(
	inningID string,
	req models.RecordDeliveryRequest,
) error {

	tx, err := database.DB.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	legalBalls, err := dbHelper.GetLegalBalls(
		tx,
		inningID,
	)
	if err != nil {
		return err
	}

	totalRuns := req.RunsBat + req.Extras
	isLegalDelivery := true
	if req.ExtraType != nil &&
		(*req.ExtraType == "wide" ||
			*req.ExtraType == "no_ball") {

		isLegalDelivery = false
	}

	parsedInningID, err := uuid.Parse(inningID)
	if err != nil {
		return err
	}

	if req.ExtraType != nil && *req.ExtraType == "" {
		req.ExtraType = nil
	}
	if req.WicketType != nil && *req.WicketType == "" {
		req.WicketType = nil
	}

	overNumber := legalBalls / 6
	ballNumber := (legalBalls % 6) + 1
	delivery := models.DeliveryRecord{
		InningID:        parsedInningID,
		OverNumber:      overNumber,
		BallNumber:      ballNumber,
		StrikerID:       req.StrikerID,
		NonStrikerID:    req.NonStrikerID,
		BowlerID:        req.BowlerID,
		RunsBat:         req.RunsBat,
		Extras:          req.Extras,
		ExtraType:       req.ExtraType,
		TotalRuns:       totalRuns,
		Wicket:          req.Wicket,
		WicketType:      req.WicketType,
		FielderID:       req.FielderID,
		PlayerOutID:     req.PlayerOutID,
		IsFreeHit:       req.IsFreeHit,
		IsLegalDelivery: isLegalDelivery,
	}

	err = dbHelper.InsertDelivery(
		tx,
		delivery,
	)
	if err != nil {
		return err
	}

	err = dbHelper.UpdateInningStats(
		tx,
		inningID,
		totalRuns,
		req.Extras,
		isLegalDelivery,
		req.Wicket,
		legalBalls,
	)
	if err != nil {
		return err
	}

	err = dbHelper.UpdateLiveMatchStats(
		tx,
		inningID,
		totalRuns,
		req.Wicket,
		isLegalDelivery,
	)
	if err != nil {
		return err
	}

	isLegalForBatter := isLegalDelivery
	if req.ExtraType != nil &&
		*req.ExtraType == "no_ball" {
		isLegalForBatter = true
	}

	isStrikerOut := false
	var dismissal *string
	if req.Wicket &&
		req.PlayerOutID != nil &&
		*req.PlayerOutID == req.StrikerID {
		isStrikerOut = true
		dismissal = req.WicketType
	}

	err = dbHelper.UpdateBattingScorecard(
		tx,
		inningID,
		req.StrikerID,
		req.RunsBat,
		isLegalForBatter,
		isStrikerOut,
		dismissal,
	)
	if err != nil {
		return err
	}

	if req.Wicket &&
		req.PlayerOutID != nil &&
		req.NonStrikerID != nil &&
		*req.PlayerOutID == *req.NonStrikerID {

		err = dbHelper.UpdateBattingScorecard(
			tx,
			inningID,
			*req.NonStrikerID,
			0,
			false,
			true,
			req.WicketType,
		)
		if err != nil {
			return err
		}
	}

	err = dbHelper.UpdateBowlingScorecard(
		tx,
		inningID,
		req.BowlerID,
		totalRuns,
		isLegalDelivery,
		req.Wicket,
		req.WicketType,
	)
	matchID, err := dbHelper.GetMatchIDFromInning(
		tx,
		inningID,
	)

	if err != nil {
		return err
	}
	err = dbHelper.UpdateBatterMatchStats(
		tx,
		matchID,
		req.StrikerID,
		req.RunsBat,
		isLegalForBatter,
	)
	if err != nil {
		return err
	}

	if req.Wicket && req.PlayerOutID != nil && req.NonStrikerID != nil && *req.PlayerOutID == *req.NonStrikerID {
		err = dbHelper.UpdateBatterMatchStats(
			tx,
			matchID,
			*req.NonStrikerID,
			0,
			false,
		)
		if err != nil {
			return err
		}

		_, err = tx.Exec(`UPDATE matches SET non_striker_id = NULL WHERE id = $1`, matchID)
		if err != nil {
			return err
		}
		_, err = tx.Exec(`UPDATE live_match_stats SET non_striker_id = NULL WHERE match_id = $1`, matchID)
		if err != nil {
			return err
		}
	}

	if isStrikerOut {
		_, err = tx.Exec(`UPDATE matches SET striker_id = NULL WHERE id = $1`, matchID)
		if err != nil {
			return err
		}
		_, err = tx.Exec(`UPDATE live_match_stats SET striker_id = NULL WHERE match_id = $1`, matchID)
		if err != nil {
			return err
		}
	}

	isBowlerWicket := req.Wicket &&
		req.WicketType != nil &&
		*req.WicketType != "run_out" &&
		*req.WicketType != "retired_hurt"

	err = dbHelper.UpdateBowlerMatchStats(
		tx,
		matchID,
		req.BowlerID,
		totalRuns,
		isLegalDelivery,
		isBowlerWicket,
	)
	if err != nil {
		return err
	}

	if req.Wicket && req.FielderID != nil && req.WicketType != nil {
		err = dbHelper.UpdateFielderMatchStats(
			tx,
			matchID,
			*req.FielderID,
			*req.WicketType,
		)
		if err != nil {
			return err
		}
	}

	rotateDueToRuns := req.RunsBat%2 != 0

	nextLegalBalls := legalBalls

	if isLegalDelivery {
		nextLegalBalls++
	}

	rotateDueToOverEnd :=
		isLegalDelivery &&
			nextLegalBalls%6 == 0

	if rotateDueToRuns != rotateDueToOverEnd {

		err = dbHelper.RotateStrike(
			tx,
			inningID,
		)
		if err != nil {
			return err
		}
	}

	_, err = dbHelper.CheckAndConcludeMatch(
		tx,
		inningID,
	)
	if err != nil {
		return err
	}

	return tx.Commit()
}
