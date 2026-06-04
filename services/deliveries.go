package services

import (
	"backend/database"
	"backend/database/dbHelper"
	"backend/models"
	"context"
)

func RecordDelivery(
	inningID string,
	req models.RecordDeliveryRequest,
) error {

	ctx := context.Background()
	tx, err := database.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	legalBalls, err := dbHelper.GetLegalBalls(
		ctx,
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

	overNumber := legalBalls / 6
	ballNumber := (legalBalls % 6) + 1
	delivery := models.DeliveryRecord{
		InningID:        req.InningID,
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
		ctx,
		tx,
		delivery,
	)
	if err != nil {
		return err
	}

	err = dbHelper.UpdateInningStats(
		ctx,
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
		ctx,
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
		ctx,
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

	// Handle non-striker out (e.g., run out)
	if req.Wicket &&
		req.PlayerOutID != nil &&
		req.NonStrikerID != nil &&
		*req.PlayerOutID == *req.NonStrikerID {

		err = dbHelper.UpdateBattingScorecard(
			ctx,
			tx,
			inningID,
			*req.NonStrikerID,
			0,     // No runs added for the ball they didn't face
			false, // Not a legal delivery faced by them
			true,  // They are out
			req.WicketType,
		)
		if err != nil {
			return err
		}
	}

	err = dbHelper.UpdateBowlingScorecard(
		ctx,
		tx,
		inningID,
		req.BowlerID,
		totalRuns,
		isLegalDelivery,
		req.Wicket,
		req.WicketType,
	)
	matchID, err := dbHelper.GetMatchIDFromInning(
		ctx,
		tx,
		inningID,
	)

	if err != nil {
		return err
	}
	err = dbHelper.UpdateBatterMatchStats(
		ctx,
		tx,
		matchID,
		req.StrikerID,
		req.RunsBat,
		isLegalForBatter,
	)
	if err != nil {
		return err
	}

	// Update non-striker match stats if they are out
	if req.Wicket && req.PlayerOutID != nil && req.NonStrikerID != nil && *req.PlayerOutID == *req.NonStrikerID {
		err = dbHelper.UpdateBatterMatchStats(
			ctx,
			tx,
			matchID,
			*req.NonStrikerID,
			0,
			false,
		)
		if err != nil {
			return err
		}
	}

	isBowlerWicket := req.Wicket &&
		req.WicketType != nil &&
		*req.WicketType != "run_out" &&
		*req.WicketType != "retired_hurt"

	err = dbHelper.UpdateBowlerMatchStats(
		ctx,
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

	// Update fielder stats
	if req.Wicket && req.FielderID != nil && req.WicketType != nil {
		err = dbHelper.UpdateFielderMatchStats(
			ctx,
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
			ctx,
			tx,
			inningID,
		)
		if err != nil {
			return err
		}
	}

	_, err = dbHelper.CheckAndConcludeMatch(
		ctx,
		tx,
		inningID,
	)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}
