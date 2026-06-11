package models

import (
	"github.com/google/uuid"
)

type RecordDeliveryRequest struct {
	InningID     uuid.UUID  `json:"inning_id,omitempty"`
	StrikerID    uuid.UUID  `json:"striker_id" binding:"required"`
	NonStrikerID *uuid.UUID `json:"non_striker_id,omitempty"`
	BowlerID     uuid.UUID  `json:"bowler_id" binding:"required"`
	RunsBat      int        `json:"runs_bat"`
	Extras       int        `json:"extras"`
	ExtraType    *string    `json:"extra_type,omitempty"`
	Wicket       bool       `json:"wicket"`
	WicketType   *string    `json:"wicket_type,omitempty"`
	FielderID    *uuid.UUID `json:"fielder_id,omitempty"`
	PlayerOutID  *uuid.UUID `json:"player_out_id,omitempty"`
	IsFreeHit    bool       `json:"is_free_hit"`
}

type DeliveryRecord struct {
	ID              uuid.UUID  `db:"id"`
	InningID        uuid.UUID  `db:"inning_id"`
	OverNumber      int        `db:"over_number"`
	BallNumber      int        `db:"ball_number"`
	StrikerID       uuid.UUID  `db:"striker_id"`
	NonStrikerID    *uuid.UUID `db:"non_striker_id"`
	BowlerID        uuid.UUID  `db:"bowler_id"`
	RunsBat         int        `db:"runs_bat"`
	Extras          int        `db:"extras"`
	ExtraType       *string    `db:"extra_type"`
	TotalRuns       int        `db:"total_runs"`
	Wicket          bool       `db:"wicket"`
	WicketType      *string    `db:"wicket_type"`
	FielderID       *uuid.UUID `db:"fielder_id"`
	PlayerOutID     *uuid.UUID `db:"player_out_id"`
	IsFreeHit       bool       `db:"is_free_hit"`
	IsLegalDelivery bool       `db:"is_legal_delivery"`
}
