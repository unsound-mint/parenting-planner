package demo

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/unsound-mint/parenting-planner/api/internal/store"
)

// Baby passport demo data: emergency contacts and the child's allergies.
// Names and numbers are invented.

// seedEmergencyContacts adds the people to call about the baby, shown on the
// baby passport card.
func seedEmergencyContacts(ctx context.Context, q *store.Queries, familyID uuid.UUID) error {
	for _, c := range []store.CreateEmergencyContactParams{
		{FamilyID: familyID, Name: "Linda", Relation: "Grandmother", Phone: "(512) 555-0171"},
		{FamilyID: familyID, Name: "Robert", Relation: "Uncle", Phone: "(512) 555-0188"},
	} {
		if _, err := q.CreateEmergencyContact(ctx, c); err != nil {
			return err
		}
	}
	return nil
}

// childAllergy records an allergy of the child, owned by a parent.
func (s *seeder) childAllergy(child uuid.UUID, owner uuid.UUID, visibility, substance, certainty, reaction string, notedOn time.Time) {
	if s.err != nil {
		return
	}
	_, s.err = s.q.CreateAllergy(s.ctx, store.CreateAllergyParams{
		FamilyID: s.fam, SubjectChildID: uuid.NullUUID{UUID: child, Valid: true}, OwnerMemberID: owner,
		Visibility: visibility, Substance: substance, Certainty: certainty, Reaction: &reaction, NotedOn: &notedOn,
	})
}
