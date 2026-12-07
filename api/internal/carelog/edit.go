package carelog

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/unsound-mint/parenting-planner/api/internal/access"
	"github.com/unsound-mint/parenting-planner/api/internal/live"
	"github.com/unsound-mint/parenting-planner/api/internal/store"
)

var (
	ErrNoEntry      = errors.New("no such care log entry")
	ErrNotYourEntry = errors.New("a caregiver may change only their own entries")
)

// lockEntry finds an entry the person may change: a parent any entry, a
// caregiver only their own.
func lockEntry(ctx context.Context, q *store.Queries, familyID uuid.UUID, p Person, id uuid.UUID) (store.CareLogEntry, error) {
	e, err := q.GetCareLogEntryForUpdate(ctx, store.GetCareLogEntryForUpdateParams{ID: id, FamilyID: familyID})
	if errors.Is(err, pgx.ErrNoRows) {
		return e, ErrNoEntry
	}
	if err != nil {
		return e, err
	}
	if !p.isParent() && e.AuthorMemberID != p.ID {
		return e, ErrNotYourEntry
	}
	return e, nil
}

// UpdateEntry replaces an entry's details, with the same checks as CreateEntry.
// The author stays.
func UpdateEntry(ctx context.Context, pool *pgxpool.Pool, familyID uuid.UUID, p Person, id uuid.UUID, in NewEntry, now time.Time) (store.CareLogEntry, error) {
	switch {
	case in.Kind == "feed" && in.FeedMethod == nil, in.Kind == "diaper" && in.Diaper == nil:
		return store.CareLogEntry{}, ErrMissingDetail
	case in.EndedAt != nil && in.EndedAt.Before(in.StartedAt):
		return store.CareLogEntry{}, ErrBadTimes
	}
	var out store.CareLogEntry
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		q := store.New(tx)
		cur, err := lockEntry(ctx, q, familyID, p, id)
		if err != nil {
			return err
		}
		child := cur.ChildID
		if in.ChildID != nil && *in.ChildID != child {
			children, err := q.ListChildren(ctx, familyID)
			if err != nil {
				return err
			}
			if !slices.ContainsFunc(children, func(c store.Child) bool { return c.ID == *in.ChildID }) {
				return ErrBadChild
			}
			child = *in.ChildID
		}
		out, err = q.UpdateCareLogEntry(ctx, store.UpdateCareLogEntryParams{
			ID: id, FamilyID: familyID, ChildID: child, Kind: in.Kind, StartedAt: in.StartedAt,
			EndedAt: tsOf(in.EndedAt), FeedMethod: in.FeedMethod, AmountMl: amountOf(in.AmountMl), Diaper: in.Diaper, Note: in.Note,
		})
		if err != nil {
			return err
		}
		if err := audit(ctx, q, familyID, p, access.ActionUpdate, entityEntry, id.String()); err != nil {
			return err
		}
		return live.Publish(ctx, q, familyID, live.Event{Kind: live.CareLog, EntityID: id.String(), Actor: p.ID, NeedsPermission: "care_log"}, now)
	})
	return out, err
}

// DeleteEntry removes an entry, under the same rule as UpdateEntry.
func DeleteEntry(ctx context.Context, pool *pgxpool.Pool, familyID uuid.UUID, p Person, id uuid.UUID, now time.Time) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		q := store.New(tx)
		if _, err := lockEntry(ctx, q, familyID, p, id); err != nil {
			return err
		}
		if _, err := q.DeleteCareLogEntry(ctx, store.DeleteCareLogEntryParams{ID: id, FamilyID: familyID}); err != nil {
			return err
		}
		if err := audit(ctx, q, familyID, p, access.ActionDelete, entityEntry, id.String()); err != nil {
			return err
		}
		return live.Publish(ctx, q, familyID, live.Event{Kind: live.CareLog, EntityID: id.String(), Actor: p.ID, NeedsPermission: "care_log"}, now)
	})
}
