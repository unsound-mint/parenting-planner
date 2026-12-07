package wellbeing

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/unsound-mint/parenting-planner/api/internal/access"
	"github.com/unsound-mint/parenting-planner/api/internal/store"
)

var ErrNoMoodCheckin = errors.New("no such mood check-in")

// UpdateMoodCheckin lets the author correct a check-in. The time it was
// recorded stays, so the patterns and the plan read it on the same day.
func UpdateMoodCheckin(ctx context.Context, pool *pgxpool.Pool, familyID, actor, id uuid.UUID, in NewMoodCheckin) (store.MoodCheckin, error) {
	var out store.MoodCheckin
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		q := store.New(tx)
		c, err := q.UpdateOwnMoodCheckinVisibleToParent(ctx, store.UpdateOwnMoodCheckinVisibleToParentParams{
			ID: id, FamilyID: familyID, ViewerID: actor, Visibility: string(in.Visibility),
			Mood: in.Mood, Energy: in.Energy, SleepHours: in.SleepHours, Note: in.Note,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNoMoodCheckin
		}
		if err != nil {
			return err
		}
		out = c
		return access.Audit(ctx, q, familyID, actor, access.ActionUpdate, entityMoodCheckin, id.String())
	})
	return out, err
}

// DeleteMoodCheckin removes one of the author's own check-ins.
func DeleteMoodCheckin(ctx context.Context, pool *pgxpool.Pool, familyID, actor, id uuid.UUID) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		q := store.New(tx)
		n, err := q.DeleteOwnMoodCheckinVisibleToParent(ctx, store.DeleteOwnMoodCheckinVisibleToParentParams{ID: id, FamilyID: familyID, ViewerID: actor})
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNoMoodCheckin
		}
		return access.Audit(ctx, q, familyID, actor, access.ActionDelete, entityMoodCheckin, id.String())
	})
}
