package httpapi_test

// Editing and deleting what a family member entered: tasks, diary entries,
// mood check-ins, care log entries and appointment questions.

import (
	"bytes"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/unsound-mint/parenting-planner/api/internal/httpapi"
	"github.com/unsound-mint/parenting-planner/api/internal/testutil"
)

func TestTasksCanBeEditedAndDeleted(t *testing.T) {
	c := testutil.New(t)
	fam := c.StartDemo("pregnancy")
	mom, jake := testutil.Parent(t, fam, httpapi.ParentRoleMother), testutil.Parent(t, fam, httpapi.ParentRolePartner)

	var task httpapi.Task
	c.Post(tasksPath(mom.Id), map[string]any{"title": "Call the pediatrician", "dueOn": "2026-12-01", "detail": "Ask about visits"}, http.StatusCreated, &task)
	item := tasksPath(mom.Id) + "/" + task.Id.String()

	c.Patch(item, map[string]any{}, http.StatusBadRequest, nil)
	c.Patch(item, map[string]any{"title": ""}, http.StatusBadRequest, nil)
	c.Patch(item, map[string]any{"dueOn": "2026-12-02", "clearDue": true}, http.StatusBadRequest, nil)

	var got httpapi.Task
	c.Patch(item, map[string]any{"title": "Choose a pediatrician", "detail": ""}, http.StatusOK, &got)
	if got.Title != "Choose a pediatrician" || got.Detail != nil || got.DueOn == nil || got.DueOn.String() != "2026-12-01" || got.Done {
		t.Errorf("title changes, empty detail clears, the rest stays: %+v", got)
	}
	// The other parent may edit too, and done can travel with an edit.
	got = httpapi.Task{} // decoding leaves fields the response omits
	c.Patch(tasksPath(jake.Id)+"/"+task.Id.String(), map[string]any{"clearDue": true, "done": true}, http.StatusOK, &got)
	if got.DueOn != nil || !got.Done || got.DoneById == nil || *got.DoneById != jake.Id {
		t.Errorf("clearDue and done: %+v", got)
	}

	// A seeded paperwork item with a computed deadline gets a plain date.
	var paper httpapi.Task
	for _, it := range taskList(c, mom.Id, "?kind=paperwork") {
		if it.DueAnchor != nil {
			paper = it
		}
	}
	got = httpapi.Task{}
	c.Patch(tasksPath(mom.Id)+"/"+paper.Id.String(), map[string]any{"dueOn": "2027-01-15"}, http.StatusOK, &got)
	if got.DueAnchor != nil || got.DueOn == nil || got.DueOn.String() != "2027-01-15" {
		t.Errorf("a plain date replaces the anchor: %+v", got)
	}

	// Another family cannot touch it.
	other := testutil.New(t)
	otherMom := testutil.Parent(t, other.StartDemo("pregnancy"), httpapi.ParentRoleMother)
	other.Delete(tasksPath(otherMom.Id)+"/"+task.Id.String(), http.StatusNotFound, nil)

	c.Delete(item, http.StatusNoContent, nil)
	c.Delete(item, http.StatusNotFound, nil)
	if byTitle(taskList(c, mom.Id, ""), "Choose a pediatrician").Id == task.Id {
		t.Error("deleted task still listed")
	}
}

func TestOnlyTheAuthorEditsOrDeletesADiaryEntry(t *testing.T) {
	c := testutil.New(t)
	fam := c.StartDemo("pregnancy")
	mom, jake := testutil.Parent(t, fam, httpapi.ParentRoleMother), testutil.Parent(t, fam, httpapi.ParentRolePartner)

	var e httpapi.DiaryEntry
	c.Post(diaryPath(mom), map[string]any{"body": "Nervous about the birth", "visibility": "partner", "mood": 2}, http.StatusCreated, &e)
	id := "/" + e.Id.String()

	c.Patch(diaryPath(mom)+id, map[string]any{"visibility": "partner", "body": ""}, http.StatusBadRequest, nil)
	// The partner can read it but cannot change or delete it.
	c.Patch(diaryPath(jake)+id, map[string]any{"visibility": "private", "body": "x"}, http.StatusNotFound, nil)
	c.Delete(diaryPath(jake)+id, http.StatusNotFound, nil)

	var got httpapi.DiaryEntry
	c.Patch(diaryPath(mom)+id, map[string]any{"visibility": "partner", "body": "Calmer after the class", "mood": 4}, http.StatusOK, &got)
	if got.Body != "Calmer after the class" || got.Mood == nil || *got.Mood != 4 || got.Visibility != httpapi.VisibilityPartner {
		t.Errorf("edit: %+v", got)
	}
	if b := diaryBodies(c, jake); b["Calmer after the class"].Id != e.Id {
		t.Errorf("the partner reads the new text, got %v", keys(b))
	}
	var raw []byte
	if err := c.Pool.QueryRow(t.Context(), `SELECT body_sealed FROM diary_entries WHERE id = $1`, e.Id).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte("Calmer")) {
		t.Error("the edited text must be stored encrypted")
	}

	c.Delete(diaryPath(mom)+id, http.StatusNoContent, nil)
	c.Delete(diaryPath(mom)+id, http.StatusNotFound, nil)
	if _, ok := diaryBodies(c, mom)["Calmer after the class"]; ok {
		t.Error("deleted entry still listed")
	}
	if n := c.AuditCount(fam.Id, "update", "diary_entry"); n != 1 {
		t.Errorf("update audit rows = %d", n)
	}
	if n := c.AuditCount(fam.Id, "delete", "diary_entry"); n != 1 {
		t.Errorf("delete audit rows = %d", n)
	}
}

func TestMoodCheckinsCanBeCorrectedAndDeletedByTheirAuthor(t *testing.T) {
	c := testutil.New(t)
	fam := c.StartDemo("pregnancy")
	mom, jake := testutil.Parent(t, fam, httpapi.ParentRoleMother), testutil.Parent(t, fam, httpapi.ParentRolePartner)
	base := "/api/members/" + mom.Id.String() + "/mood-checkins"

	// Today's low check-in completes the seeded pattern (TestThirdLowDayCompletesThePattern).
	var low httpapi.MoodCheckin
	c.Post(base, lowCheckin(httpapi.VisibilityPartner), http.StatusCreated, &low)
	if len(patternsOf(c, mom.Id).Items) != 1 {
		t.Fatal("want the low-mood pattern after the third low day")
	}
	item := base + "/" + low.Id.String()
	jakeItem := "/api/members/" + jake.Id.String() + "/mood-checkins/" + low.Id.String()

	c.Put(item, map[string]any{"mood": 9, "energy": 3, "sleepHours": 7, "visibility": "private"}, http.StatusBadRequest, nil)
	c.Put(jakeItem, map[string]any{"mood": 4, "energy": 3, "sleepHours": 7, "visibility": "private"}, http.StatusNotFound, nil)
	c.Delete(jakeItem, http.StatusNotFound, nil)

	// Correcting it to a good day ends the pattern.
	var got httpapi.MoodCheckin
	c.Put(item, map[string]any{"mood": 4, "energy": 4, "sleepHours": 8, "visibility": "private"}, http.StatusOK, &got)
	if got.Mood != 4 || got.Visibility != httpapi.VisibilityPrivate || !got.RecordedAt.Equal(low.RecordedAt) {
		t.Errorf("update: %+v", got)
	}
	if n := len(patternsOf(c, mom.Id).Items); n != 0 {
		t.Errorf("a corrected check-in must end the pattern, got %d", n)
	}

	c.Delete(item, http.StatusNoContent, nil)
	c.Delete(item, http.StatusNotFound, nil)
	var l httpapi.MoodCheckinList
	c.Get(base, http.StatusOK, &l)
	if slices.ContainsFunc(l.Items, func(m httpapi.MoodCheckin) bool { return m.Id == low.Id }) {
		t.Error("deleted check-in still listed")
	}
	if c.AuditCount(fam.Id, "update", "mood_checkin") != 1 || c.AuditCount(fam.Id, "delete", "mood_checkin") != 1 {
		t.Error("mood check-in edits must be audited")
	}
}

func TestCareLogEntriesCanBeCorrectedAndDeleted(t *testing.T) {
	c := testutil.New(t)
	p := newbornFamily(c, t)

	var mine, nannys httpapi.CareLogEntry
	c.Post(careLog(p.mom.Id), map[string]any{"kind": "sleep", "startedAt": ago(2 * time.Hour)}, http.StatusCreated, &mine)
	c.Post(careLog(p.nanny.Id), map[string]any{"kind": "diaper", "diaper": "wet", "startedAt": ago(time.Hour)}, http.StatusCreated, &nannys)

	var got httpapi.CareLogEntry
	feed := map[string]any{"kind": "feed", "feedMethod": "bottle_formula", "amountMl": 90, "startedAt": ago(2 * time.Hour), "endedAt": ago(90 * time.Minute)}
	c.Put(careLog(p.mom.Id)+"/"+mine.Id.String(), map[string]any{"kind": "feed", "startedAt": ago(time.Hour)}, http.StatusBadRequest, nil)
	c.Put(careLog(p.mom.Id)+"/"+mine.Id.String(), feed, http.StatusOK, &got)
	if got.Kind != httpapi.Feed || got.AmountMl == nil || *got.AmountMl != 90 || got.AuthorId != p.mom.Id {
		t.Errorf("update: %+v", got)
	}

	// A caregiver may change only their own entry; a parent may change any.
	c.Put(careLog(p.nanny.Id)+"/"+mine.Id.String(), feed, http.StatusForbidden, nil)
	c.Delete(careLog(p.nanny.Id)+"/"+mine.Id.String(), http.StatusForbidden, nil)
	c.Put(careLog(p.nanny.Id)+"/"+nannys.Id.String(), map[string]any{"kind": "diaper", "diaper": "both", "startedAt": ago(time.Hour)}, http.StatusOK, nil)
	if n := c.AuditCount(p.fam.Id, "update", "care_log_entry"); n != 1 {
		t.Errorf("a caregiver's change is audited, a parent's is not: %d rows", n)
	}
	c.Delete(careLog(p.partner.Id)+"/"+nannys.Id.String(), http.StatusNoContent, nil)
	c.Delete(careLog(p.mom.Id)+"/"+mine.Id.String(), http.StatusNoContent, nil)
	c.Delete(careLog(p.mom.Id)+"/"+mine.Id.String(), http.StatusNotFound, nil)
	var l httpapi.CareLogList
	c.Get(careLog(p.mom.Id), http.StatusOK, &l)
	if len(l.Items) != 0 {
		t.Errorf("want an empty log, got %d", len(l.Items))
	}
}

func TestOnlyTheAuthorRewordsOrDeletesAQuestion(t *testing.T) {
	c := testutil.New(t)
	fam := c.StartDemo("pregnancy")
	mom, jake := testutil.Parent(t, fam, httpapi.ParentRoleMother), testutil.Parent(t, fam, httpapi.ParentRolePartner)

	var q httpapi.AppointmentQuestion
	c.Post(aqPath(mom.Id), map[string]any{"text": "Is travel ok?", "visibility": "private"}, http.StatusCreated, &q)
	item := "/" + q.Id.String()

	c.Patch(aqPath(mom.Id)+item, map[string]any{}, http.StatusBadRequest, nil)
	var got httpapi.AppointmentQuestion
	c.Patch(aqPath(mom.Id)+item, map[string]any{"text": "Is a flight at 30 weeks ok?", "visibility": "partner"}, http.StatusOK, &got)
	if got.Text != "Is a flight at 30 weeks ok?" || got.Visibility != httpapi.VisibilityPartner || got.Answered {
		t.Errorf("reword: %+v", got)
	}
	if aqByText(aqList(c, jake.Id, ""), "Is a flight at 30 weeks ok?").Id != q.Id {
		t.Error("the partner sees the shared question")
	}
	c.Patch(aqPath(jake.Id)+item, map[string]any{"text": "x"}, http.StatusNotFound, nil)
	c.Delete(aqPath(jake.Id)+item, http.StatusNotFound, nil)

	// Answering still works, and keeps the text.
	c.Patch(aqPath(mom.Id)+item, map[string]any{"answered": true, "answer": "Yes, with a letter"}, http.StatusOK, &got)
	if !got.Answered || got.Text != "Is a flight at 30 weeks ok?" {
		t.Errorf("answer: %+v", got)
	}

	c.Delete(aqPath(mom.Id)+item, http.StatusNoContent, nil)
	c.Delete(aqPath(mom.Id)+item, http.StatusNotFound, nil)
	if aqByText(aqList(c, mom.Id, ""), "Is a flight at 30 weeks ok?").Id == q.Id {
		t.Error("deleted question still listed")
	}
	if n := c.AuditCount(fam.Id, "delete", "appointment_question"); n != 1 {
		t.Errorf("delete audit rows = %d", n)
	}
}
