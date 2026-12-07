package httpapi

import (
	"context"
	"errors"

	"github.com/unsound-mint/parenting-planner/api/internal/access"
	"github.com/unsound-mint/parenting-planner/api/internal/wellbeing"
)

var errNoMoodCheckin = Error{Code: "not_found", Message: "no such mood check-in"}

func (s *Server) UpdateMoodCheckin(ctx context.Context, req UpdateMoodCheckinRequestObject) (UpdateMoodCheckinResponseObject, error) {
	familyID, _, kind, err := s.actingMember(ctx, req.MemberId)
	switch {
	case err != nil:
		return nil, err
	case kind == errUnauthorized:
		return UpdateMoodCheckin401JSONResponse(errNoSession), nil
	case kind == errNotFound:
		return UpdateMoodCheckin404JSONResponse(errNoMember), nil
	}
	b := req.Body
	c, err := wellbeing.UpdateMoodCheckin(ctx, s.pool, familyID, req.MemberId, req.CheckinId, wellbeing.NewMoodCheckin{
		Mood: int16(b.Mood), Energy: int16(b.Energy), SleepHours: float64(b.SleepHours), Note: b.Note,
		Visibility: access.Visibility(b.Visibility),
	})
	if errors.Is(err, wellbeing.ErrNoMoodCheckin) {
		return UpdateMoodCheckin404JSONResponse(errNoMoodCheckin), nil
	}
	if err != nil {
		return nil, err
	}
	return UpdateMoodCheckin200JSONResponse(moodCheckinOut(c)), nil
}

func (s *Server) DeleteMoodCheckin(ctx context.Context, req DeleteMoodCheckinRequestObject) (DeleteMoodCheckinResponseObject, error) {
	familyID, _, kind, err := s.actingMember(ctx, req.MemberId)
	switch {
	case err != nil:
		return nil, err
	case kind == errUnauthorized:
		return DeleteMoodCheckin401JSONResponse(errNoSession), nil
	case kind == errNotFound:
		return DeleteMoodCheckin404JSONResponse(errNoMember), nil
	}
	err = wellbeing.DeleteMoodCheckin(ctx, s.pool, familyID, req.MemberId, req.CheckinId)
	if errors.Is(err, wellbeing.ErrNoMoodCheckin) {
		return DeleteMoodCheckin404JSONResponse(errNoMoodCheckin), nil
	}
	if err != nil {
		return nil, err
	}
	return DeleteMoodCheckin204Response{}, nil
}
