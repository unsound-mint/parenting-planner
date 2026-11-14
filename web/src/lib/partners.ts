// The partner pages that seeded offers link to (api/internal/offers seedOffers,
// URL https://<site>/partners/<slug>). The brands are invented, so the page
// shows the offer and a code instead of sending the parent to a shop.
export type Partner = { name: string; offer: string; detail: string; code: string; terms: string };

export const partners: Record<string, Partner> = {
  "mossy-diapers": {
    name: "Mossy Diapers",
    offer: "First box of diapers, half price",
    detail: "Soft, fragrance-free diapers delivered before the due date.",
    code: "MOSSY-HALF",
    terms: "One box per family. Newborn and size 1.",
  },
  "harbor-classes": {
    name: "Harbor Birth Classes",
    offer: "Online childbirth class, first session free",
    detail: "Evening sessions for two. Recordings stay for 30 days.",
    code: "HARBOR-FIRST",
    terms: "The first session of any evening course.",
  },
  "little-lantern": {
    name: "Little Lantern",
    offer: "Night light and white noise, one device",
    detail: "A dim amber light that is easy on tired eyes at 3 am.",
    code: "LANTERN-15",
    terms: "15% off the device, one per family.",
  },
  "willow-planners": {
    name: "Willow Planners",
    offer: "A printed family budget planner",
    detail: "Twelve months of pages for the costs of a growing family.",
    code: "WILLOW-PLAN",
    terms: "Free shipping on the first planner.",
  },
  "bramble-books": {
    name: "Bramble Books",
    offer: "Three picture books a month, first box free",
    detail: "Chosen by age, with a short note for whoever reads aloud.",
    code: "BRAMBLE-BOX",
    terms: "The first monthly box. Cancel any time.",
  },
  "pebble-rides": {
    name: "Pebble Rides",
    offer: "Car seat check at home, 20% off",
    detail: "A certified technician checks the fit in your own car.",
    code: "PEBBLE-20",
    terms: "One visit, up to two seats.",
  },
  "fern-meals": {
    name: "Fern & Co",
    offer: "Meal kits for the first month home",
    detail: "Ten simple dinners that reheat in minutes.",
    code: "FERN-HOME",
    terms: "10% off the first month.",
  },
};
