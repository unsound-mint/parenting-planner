package demo

// Seed helpers shared by the four demo families: calendar events at sensible
// local times, appointments with questions, leave plans, thank-you notes,
// passport values and psychologist slots. Everything is relative to the day
// the family starts, so a family looks the same whenever it is created. All
// names, clinics and addresses are invented.

import (
	"context"
	"time"
	_ "time/tzdata" // the API image has no zoneinfo; demo times are New York times

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/unsound-mint/parenting-planner/api/internal/store"
	"github.com/unsound-mint/parenting-planner/api/internal/thanks"
)

// displayZone is the zone the web app shows times in.
var displayZone = mustZone("America/New_York")

func mustZone(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// localAt is h:m on the calendar day today+days, in the display zone. Seeded
// events use it so a 10:00 visit shows as 10:00 AM, not 5:00 AM.
func localAt(today time.Time, days, h, m int) time.Time {
	return time.Date(today.Year(), today.Month(), today.Day()+days, h, m, 0, 0, displayZone)
}

// demoEvent is one calendar event of a demo family.
type demoEvent struct {
	owner      uuid.UUID
	kind       string // appointment, class, reminder, other
	title      string
	days       int // from today
	h, m       int // local start time
	minutes    int // length; 0 = no end time
	location   string
	visibility string // family unless set
	attendees  []uuid.UUID
	questions  []demoQuestion
}

type demoQuestion struct {
	owner      uuid.UUID
	visibility string
	body       string
	daysAgo    int
}

// seedEvents adds the events and their questions and returns the event ids in order.
func seedEvents(ctx context.Context, q *store.Queries, fam uuid.UUID, today time.Time, events []demoEvent) ([]uuid.UUID, error) {
	ids := make([]uuid.UUID, 0, len(events))
	for _, e := range events {
		start := localAt(today, e.days, e.h, e.m)
		var end pgtype.Timestamptz
		if e.minutes > 0 {
			end = pgtype.Timestamptz{Time: start.Add(time.Duration(e.minutes) * time.Minute), Valid: true}
		}
		vis := e.visibility
		if vis == "" {
			vis = "family"
		}
		var loc *string
		if e.location != "" {
			loc = ptr(e.location)
		}
		row, err := q.CreateCalendarEvent(ctx, store.CreateCalendarEventParams{
			FamilyID: fam, OwnerMemberID: e.owner, Visibility: vis, Kind: e.kind, Title: e.title,
			StartsAt: start.UTC(), EndsAt: end, Location: loc,
		})
		if err != nil {
			return nil, err
		}
		for _, a := range e.attendees {
			if err := q.AddCalendarEventAttendee(ctx, store.AddCalendarEventAttendeeParams{EventID: row.ID, MemberID: a}); err != nil {
				return nil, err
			}
		}
		for _, aq := range e.questions {
			if _, err := q.CreateAppointmentQuestion(ctx, store.CreateAppointmentQuestionParams{
				FamilyID: fam, OwnerMemberID: aq.owner, Visibility: aq.visibility, AskedForEventID: row.ID, Body: aq.body,
				CreatedAt: today.AddDate(0, 0, -aq.daysAgo).Add(19 * time.Hour),
			}); err != nil {
				return nil, err
			}
		}
		ids = append(ids, row.ID)
	}
	return ids, nil
}

// demoThanks is a thank-you note sent daysAgo days before today at a local hour.
type demoThanks struct {
	from, to uuid.UUID
	body     string
	daysAgo  int
	h        int
}

func seedThanks(ctx context.Context, q *store.Queries, fam uuid.UUID, today time.Time, notes []demoThanks) error {
	for _, n := range notes {
		at := localAt(today, -n.daysAgo, n.h, 0).UTC()
		if err := thanks.Seed(ctx, q, fam, n.from, n.to, n.body, thanks.Key("note", n.to, at), at); err != nil {
			return err
		}
	}
	return nil
}

// demoLeave is one parent's leave plan.
type demoLeave struct {
	member                    uuid.UUID
	state                     string
	employees, months, hours  int32
	startsOn                  time.Time
	weeks                     int32
}

func seedLeave(ctx context.Context, q *store.Queries, fam uuid.UUID, plans []demoLeave) error {
	for _, l := range plans {
		start := l.startsOn
		if _, err := q.UpsertLeavePlan(ctx, store.UpsertLeavePlanParams{
			FamilyID: fam, MemberID: l.member, State: l.state, EmployerEmployees: l.employees, MonthsEmployed: l.months,
			HoursLast12Months: l.hours, StartsOn: &start, WeeksWanted: pgtype.Int4{Int32: l.weeks, Valid: true},
		}); err != nil {
			return err
		}
	}
	return nil
}

// labValue is a passport lab with a value and its reference range. Kinds that
// rules read as "done" (postpartum_visit, glucose_screen, gbs, vision_screen)
// are never seeded here.
type labValue struct {
	sub                subject
	owner              uuid.UUID
	visibility, kind   string
	takenOn            time.Time
	name, unit         string
	value              float64
	refLow, refHigh    *float64
}

func seedLabValues(ctx context.Context, q *store.Queries, fam uuid.UUID, labs []labValue) error {
	for _, l := range labs {
		m, c := l.sub.ids()
		if _, err := q.CreateLabValue(ctx, store.CreateLabValueParams{
			FamilyID: fam, SubjectMemberID: m, SubjectChildID: c, OwnerMemberID: l.owner, Visibility: l.visibility,
			Kind: l.kind, TakenOn: l.takenOn, Name: ptr(l.name), Value: ptr(l.value), Unit: ptr(l.unit), RefLow: l.refLow, RefHigh: l.refHigh,
		}); err != nil {
			return err
		}
	}
	return nil
}

// demoClinician is a care team entry with its clinic, for one parent or child
// (or the whole family when both are empty).
type demoClinician struct {
	sub                       subject
	role, name, clinic, phone string
}

func seedClinicians(ctx context.Context, q *store.Queries, fam uuid.UUID, team []demoClinician) error {
	for _, c := range team {
		m, ch := c.sub.ids()
		var clinic, phone *string
		if c.clinic != "" {
			clinic = ptr(c.clinic)
		}
		if c.phone != "" {
			phone = ptr(c.phone)
		}
		if _, err := q.CreateCareTeamMemberFor(ctx, store.CreateCareTeamMemberForParams{
			FamilyID: fam, Role: c.role, Name: c.name, Clinic: clinic, Phone: phone, SubjectMemberID: m, SubjectChildID: ch,
		}); err != nil {
			return err
		}
	}
	return nil
}

// moodDay is one check-in in a mood history.
type moodDay struct {
	daysAgo, mood, energy int
	sleep                 float64
	note                  string
}

// seedPsychologistSlots opens slots with the demo psychologist on weekdays at
// 10:00 and 15:00 Eastern for the session's whole lifetime. It returns a slot
// two days ago at 10:00, for a family that has had a session.
func seedPsychologistSlots(ctx context.Context, q *store.Queries, familyID uuid.UUID, today time.Time) (store.CreatePsychologistSlotParams, error) {
	p, err := q.GetDemoPsychologist(ctx)
	if err != nil {
		return store.CreatePsychologistSlotParams{}, err
	}
	slot := func(days, h int) store.CreatePsychologistSlotParams {
		return store.CreatePsychologistSlotParams{
			FamilyID: familyID, PsychologistID: p.ID, DurationMinutes: 50, StartsAt: localAt(today, days, h, 0).UTC(),
		}
	}
	last := int(SessionTTL/(24*time.Hour)) + 5
	for i := 0; i <= last; i++ {
		d := today.AddDate(0, 0, i)
		if d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
			continue
		}
		for _, h := range []int{10, 15} {
			if _, err := q.CreatePsychologistSlot(ctx, slot(i, h)); err != nil {
				return store.CreatePsychologistSlotParams{}, err
			}
		}
	}
	return slot(-2, 10), nil
}
