package tasks

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/unsound-mint/parenting-planner/api/internal/store"
)

// Edit changes a task's words or due date. Nil fields keep their value; an
// empty detail removes it; a due date replaces a computed deadline; ClearDue
// removes either.
type Edit struct {
	Title    *string
	Detail   *string
	DueOn    *time.Time
	ClearDue bool
}

func (e Edit) empty() bool { return e.Title == nil && e.Detail == nil && e.DueOn == nil && !e.ClearDue }

var ErrBadDue = errors.New("send dueOn or clearDue, not both")

// Update applies an Edit and, when done is set, ticks or unticks the task, in
// one transaction. The assignee or either parent may, like ticking it.
func Update(ctx context.Context, pool *pgxpool.Pool, familyID uuid.UUID, p Person, id uuid.UUID, e Edit, done *bool, now time.Time) (store.Task, error) {
	if e.DueOn != nil && e.ClearDue {
		return store.Task{}, ErrBadDue
	}
	var out store.Task
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		q := store.New(tx)
		t, err := lock(ctx, q, familyID, id)
		if err != nil {
			return err
		}
		if !p.IsParent() && t.AssigneeMemberID != p.ID {
			return ErrForbidden
		}
		out = t
		if !e.empty() {
			params := store.UpdateTaskFieldsParams{
				ID: id, FamilyID: familyID, Title: t.Title, Detail: t.Detail,
				DueOn: t.DueOn, DueAnchor: t.DueAnchor, DueOffsetDays: t.DueOffsetDays,
			}
			if e.Title != nil {
				params.Title = *e.Title
			}
			if e.Detail != nil {
				params.Detail = e.Detail
				if *e.Detail == "" {
					params.Detail = nil
				}
			}
			if e.DueOn != nil || e.ClearDue {
				params.DueOn, params.DueAnchor, params.DueOffsetDays = e.DueOn, nil, pgtype.Int4{}
			}
			if out, err = q.UpdateTaskFields(ctx, params); err != nil {
				return err
			}
		}
		if done != nil && *done != out.Done {
			var at pgtype.Timestamptz
			var by uuid.NullUUID
			if *done {
				at, by = pgtype.Timestamptz{Time: now, Valid: true}, uuid.NullUUID{UUID: p.ID, Valid: true}
			}
			if out, err = q.SetTaskDone(ctx, store.SetTaskDoneParams{ID: id, FamilyID: familyID, Done: *done, DoneAt: at, DoneByMemberID: by}); err != nil {
				return err
			}
		}
		return publish(ctx, q, familyID, p.ID, id, now)
	})
	return out, err
}

// Delete removes a task. The assignee or either parent may.
func Delete(ctx context.Context, pool *pgxpool.Pool, familyID uuid.UUID, p Person, id uuid.UUID, now time.Time) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		q := store.New(tx)
		t, err := lock(ctx, q, familyID, id)
		if err != nil {
			return err
		}
		if !p.IsParent() && t.AssigneeMemberID != p.ID {
			return ErrForbidden
		}
		if _, err := q.DeleteTask(ctx, store.DeleteTaskParams{ID: id, FamilyID: familyID}); err != nil {
			return err
		}
		return publish(ctx, q, familyID, p.ID, id, now)
	})
}
