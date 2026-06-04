package models

import "github.com/google/uuid"

type RecordDeliveryRequest struct {
	InningID     uuid.UUID  `json:"inning_id" binding:"required"`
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
	InningID        uuid.UUID
	OverNumber      int
	BallNumber      int
	StrikerID       uuid.UUID
	NonStrikerID    *uuid.UUID
	BowlerID        uuid.UUID
	RunsBat         int
	Extras          int
	ExtraType       *string
	TotalRuns       int
	Wicket          bool
	WicketType      *string
	FielderID       *uuid.UUID
	PlayerOutID     *uuid.UUID
	IsFreeHit       bool
	IsLegalDelivery bool
}
