package content

import (
	"fmt"
	"slices"
)

// MinWeek and MaxWeek bound the weekly card.
const (
	MinWeek = 4
	MaxWeek = 40
)

// Card is the weekly pregnancy card for one viewer.
//
// Size and Development come from size.go and are sourced from NHS and WHO.
type Card struct {
	Week         int
	WhyItMatters string
	Tasks        []string
	Questions    []string
	BirthPrep    []Entry
	Source       Source
	Size         Size
	Development  string
}

// window is a run of weeks that share one source. Every task and question in
// it comes from that source.
type window struct {
	from, to int
	// closes is the last week the action is recommended; 0 when it does not close.
	closes  int
	why     string
	mother  []string
	partner []string
	asks    []string
	source  Source
}

func lines(s ...string) []string { return s }

// windows cover weeks 4 to 40 with no gap; TestEveryWeekHasACard enforces it.
var windows = []window{
	{from: 4, to: 9,
		why: "Early visits set up the tests you will need later.",
		mother: lines("Book your first prenatal visit.",
			"Write down the first day of your last period; the due date is worked out from it.",
			"List your medicines, past pregnancies and family health history to bring to the visit."),
		partner: lines("Offer to come to the first visit and put the date in the calendar.",
			"Write down your own family health history to share at the visit.",
			"Talk together about smoking, alcohol and stress at home; the first visit asks about them."),
		asks: lines("Which tests will you run at the first visit?",
			"How often will we see you, and when is the first ultrasound?",
			"Which genetic screening do you offer, and when do we need to decide?"),
		source: srcNICHDVisits},
	{from: 10, to: 13, closes: 13,
		why: "First-trimester screening is optional and has a narrow window.",
		mother: lines("Decide on first-trimester screening or a cell-free DNA test.",
			"Remember that a screen gives a chance, not a diagnosis.",
			"If you want a diagnostic test, ask about CVS before week 13."),
		partner: lines("Talk through the screening choices together before the visit.",
			"Read the difference between a screening test and a diagnostic test.",
			"Offer to come to a genetic counseling visit if one is offered."),
		asks: lines("Which screening options do you offer, and what does each one tell us?",
			"Should we see a genetic counselor before we decide?",
			"How and when will we get the results?"),
		source: srcMedlineDown},
	{from: 14, to: 19, closes: 20,
		why: "A second-trimester screen is optional and works best with the first-trimester results.",
		mother: lines("Decide on the quad screen, weeks 15 to 20.",
			"Ask how the quad screen is combined with your first-trimester results.",
			"If a screen showed a higher chance, ask about amniocentesis, done around weeks 15 to 20."),
		partner: lines("Ask what you can do to help with the decision.",
			"Go over the earlier screening results together.",
			"Plan to be there when the results are discussed."),
		asks: lines("Would a quad screen add anything to our earlier results?",
			"What does a higher-chance result mean for us?",
			"Is amniocentesis an option, and what are its risks?"),
		source: srcMedlineDown},
	{from: 20, to: 21,
		why: "Knowing the warning signs now means nobody has to look them up in a hurry.",
		mother: lines("Save the urgent warning signs and your provider's after-hours number.",
			"Whenever you seek care, say that you are pregnant.",
			"If something feels not right and you are unsure, call your provider."),
		partner: lines("Read the urgent warning signs and save the same number.",
			"Learn the signs that need care at once, such as a headache that will not go away or changes in vision.",
			"Know that the same signs matter for a year after the birth."),
		asks: lines("Which symptoms should I call about the same day?",
			"What is the after-hours number, and who answers it?",
			"Which signs mean going straight to the emergency room?"),
		source: srcHearHer},
	{from: 22, to: 26,
		why: "The glucose screen is done once, at 24 weeks or later.",
		mother: lines("Book the glucose test for 24 weeks or later.",
			"Ask whether your clinic uses the one-step or the two-step test, and whether you need to fast.",
			"If the result is high, ask what the follow-up test and support look like."),
		partner: lines("Help find a time for the glucose test visit.",
			"Plan to come along; a follow-up test can take up to three hours.",
			"If treatment is needed, help with meals and walks together."),
		asks: lines("When should I schedule the glucose screen?",
			"Is it the one-step or the two-step test, and do I need to fast?",
			"If the screen is high, what happens next?"),
		source: srcUSPSTFGDM},
	{from: 27, to: 31, closes: 36,
		why: "Tdap in pregnancy protects the baby from whooping cough before their own shots.",
		mother: lines("Get one Tdap dose, early in weeks 27 to 36.",
			"Get it in this pregnancy even if you had it in an earlier one.",
			"Ask grandparents and caregivers to check that their own vaccines are up to date."),
		partner: lines("Put the Tdap visit in the shared calendar.",
			"Get your own Tdap if you are not up to date, at least 2 weeks before meeting the baby.",
			"Ask grandparents and other caregivers to do the same."),
		asks: lines("Can I get Tdap at this visit?",
			"Will the baby still need whooping cough shots at 2 months?",
			"Should the grandparents get Tdap too?"),
		source: srcCDCTdapPreg},
	{from: 32, to: 35, closes: 36,
		why: "The RSV vaccine is only given in weeks 32 to 36, and only in season.",
		mother: lines("Ask about the RSV vaccine; it is given weeks 32 to 36, September to January.",
			"Compare it with the infant antibody (nirsevimab) after birth; most babies need only one of the two.",
			"If you had the RSV vaccine in an earlier pregnancy, tell your provider."),
		partner: lines("Check the RSV vaccine date with her and put it in the calendar.",
			"Read about both options: the vaccine in pregnancy or the antibody for the baby.",
			"Ask the pediatrician whether the baby would need the antibody, given the birth month."),
		asks: lines("Is the RSV vaccine right for me this season?",
			"Should we choose the vaccine now or the antibody for the baby?",
			"If I skip the vaccine, when would the baby get nirsevimab?"),
		source: srcCDCRSV},
	{from: 36, to: 37,
		why: "The group B strep swab is done at weeks 36 to 37 in every pregnancy.",
		mother: lines("Get the group B strep swab.",
			"Have it even if a cesarean birth is planned.",
			"If it is positive, expect antibiotics during labor to protect the baby."),
		partner: lines("Go with her to the swab visit and check the route to the hospital.",
			"Know that a positive result means antibiotics during labor, not that she is sick.",
			"Know the swab is repeated in every pregnancy, at weeks 36 to 37."),
		asks: lines("When will you do the group B strep test?",
			"What happens if labor starts before the result is back?",
			"If it is positive, how are the antibiotics given?"),
		source: srcCDCGBS},
	{from: 38, to: 40,
		why: "Labor can start any day, and the call thresholds are simple to learn.",
		mother: lines("Know when to call: contractions every 5 to 10 minutes for an hour, or leaking fluid.",
			"Know the other signs: more discharge (show), pelvic pressure, a low dull backache, cramps.",
			"Ask your provider whether to wait for active labor before coming in."),
		partner: lines("Keep the provider's number and the way to the hospital ready.",
			"Time the contractions: how long each lasts and how far apart they are.",
			"Call the provider if fluid gushes or trickles."),
		asks: lines("At what point should we leave for the hospital?",
			"How can we tell false labor from real labor?",
			"Should we call before we come in?"),
		source: srcNICHDLabor},
}

// WeekCard returns the card for week and the viewer's role. familyWeek is the
// family's own completed week, which decides whether birth prep is locked.
// ok is false outside weeks 4 to 40.
func WeekCard(week int, v Viewer, familyWeek int) (Card, bool) {
	for _, w := range windows {
		if week < w.from || week > w.to {
			continue
		}
		c := Card{Week: week, WhyItMatters: w.whyFor(week), Tasks: []string{}, Questions: slices.Clone(w.asks), BirthPrep: []Entry{}, Source: w.source}
		c.Size, c.Development, _ = SizeFor(week)
		switch v.audience() {
		case Mother:
			c.Tasks = slices.Clone(w.mother)
		case Partner:
			c.Tasks = slices.Clone(w.partner)
		}
		if week >= 28 {
			for _, g := range guides {
				if g.Kind == BirthPrep && g.Weeks.contains(week) && slices.Contains(g.Audience, v.audience()) {
					c.BirthPrep = append(c.BirthPrep, Entry{Guide: g, Locked: familyWeek < BirthPrepUnlockWeek})
				}
			}
		}
		return c, true
	}
	return Card{}, false
}

// windowFor returns the window that covers week.
func windowFor(week int) (window, bool) {
	for _, w := range windows {
		if week >= w.from && week <= w.to {
			return w, true
		}
	}
	return window{}, false
}

// whyFor is the card's "why it matters" text for one week of the window.
func (w window) whyFor(week int) string {
	why := w.why
	if w.closes > week {
		why += fmt.Sprintf(" It closes at week %d, in %d weeks.", w.closes, w.closes-week)
	}
	return why
}
