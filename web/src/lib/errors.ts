// The API's `message` is written for developers. Screens show these instead,
// picked by `code`. Codes that mean different things in different places
// (invalid_request, not_found, no_child) fall back to the caller's sentence,
// or to an override the caller passes for that code.
const byCode: Record<string, string> = {
  no_session: "Your session has ended. Open the home page and pick a family to start again.",
  rate_limited: "Too many new families from this connection. Wait a few minutes, then try again.",
  forbidden: "Your access does not include this. Ask a parent if you need it.",
  slot_taken: "That time was just taken. Please pick another.",
  shift_overlap: "That overlaps a shift you already have.",
  bad_times: "The end time must come after the start time.",
  bad_attendee: "Pick people from your family circle.",
  bad_birth_date: "The birth date must be today or within the last 30 days.",
  bad_details: "These details do not fit together. Check the stage and the dates.",
  handoff_invalid: "Hand over to someone else who looks after the baby. Only one handover can wait at a time.",
  not_handoff_recipient: "Only the person it was handed to can accept it.",
  handoff_not_pending: "This handover was already accepted.",
  invitation_not_pending: "This link was already used, cancelled or has expired.",
  invitation_not_active: "This invitation was already cancelled or has expired.",
  no_upcoming_appointment: "There is no visit to attach it to yet.",
  already_requested: "You already asked this provider for an appointment.",
  already_answered: "You already answered this one.",
  already_thanked: "That one was thanked already.",
  name_exists: "That name is already on your list.",
  note_exists: "You already wrote a note for this session.",
  session_not_started: "You can write a note once the session has started.",
  visit_not_started: "You can save a note once the visit starts.",
  lesson_locked: "This lesson opens later in the pregnancy.",
  too_large: "That recording is too long. Keep voice notes under a minute.",
  payments_unavailable: "Payments are paused right now. Please try again later.",
  already_subscribed: "Your family already has this plan.",
  not_pregnant: "This only applies during a pregnancy.",
};

type ApiError = { code?: string; message?: string } | null | undefined;

// friendlyError turns an API error into a sentence for a toast or an alert.
// Never show error.message directly.
export function friendlyError(error: ApiError, fallback: string, overrides: Record<string, string> = {}): string {
  const code = error?.code;
  if (!code) return fallback;
  return overrides[code] ?? byCode[code] ?? fallback;
}
