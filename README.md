# Lensara

Lensara is a local-first Go web app for contact-lens hygiene, tear-film comfort, replacement drift, water-exposure boundaries, and eye-care conversation packets.

It is **not** a medical device, diagnosis tool, eye-exam substitute, treatment recommender, lens fitter, or prescription marketplace. Its job is to make ordinary wear-and-care mechanics visible: lens surface comfort, deposit suspicion, case/solution process gaps, water exposure, wear-time load, and stop-and-call warning signs.

## Why it exists

Contact-lens rules are easy to remember in isolation and hard to follow during travel, long screen days, pool days, late nights, makeup routines, subscription delays, and vague end-of-day discomfort. Lensara turns a day of wear into a conservative lens-state card so a wearer can distinguish routine comfort load from replacement drift, hygiene gaps, water-exposure boundaries, and symptoms that should not be normalized.

## Features

- Responsive offline-friendly Go `net/http` web app with no cloud account or external API.
- Deterministic rule engine for:
  - routine dryness/wear load,
  - deposit or replacement-cycle suspicion,
  - hygiene process gaps,
  - water exposure boundaries,
  - stop-and-call red flags.
- Care packet summarizing lens context, schedule, solution/case age, symptoms, exposures, actions already taken, and conservative boundary notice.
- JSON API and Markdown report endpoint for easy export.
- Explicit safety posture: never extend wear schedules, never recommend swimming/sleeping in lenses, never prescribe drops or solution changes, and never downgrade pain/redness/photophobia/discharge/sudden blur.

## Install and run

```bash
git clone https://github.com/mojomast/lensaraussy.git
cd lensaraussy
go test ./...
go build -o lensara .
./lensara -addr 127.0.0.1:8080
```

Open <http://127.0.0.1:8080>.

If you prefer environment variables:

```bash
PORT=9881 ./lensara
```

## CLI / API examples

Print a sample request:

```bash
./lensara -sample
```

Analyze via HTTP:

```bash
curl -s http://127.0.0.1:8080/api/sample > sample.json
curl -s -H 'Content-Type: application/json' --data @sample.json http://127.0.0.1:8080/api/analyze
curl -s -H 'Content-Type: application/json' --data @sample.json http://127.0.0.1:8080/api/report
```

## API shape

`POST /api/analyze` accepts:

- `profile`: lens category, replacement schedule, cycle day, overnight permission, solution system, backup glasses, case and solution age.
- `wear`: total hours, nap/sleep, screen load, dry air, allergy/travel/exercise context.
- `care`: handwashing, rub-and-rinse, fresh solution, topping off, case air-dry, long storage, redisinfection, expired solution, damaged/dropped lens.
- `comfort`: dryness timing, blur, redness, pain, photophobia, discharge, sudden blur, scratchiness, one-eye pattern, film, repeated drops, fresh-lens rebound.
- `events`: shower, swim, hot tub, lake/ocean, tap-water rinse, saliva, sleeping in lenses, unverified decorative lenses.

The response includes `state_label`, `scores`, `evidence`, `conservative_next_steps`, and `care_packet`.

## Development

```bash
gofmt -w main.go main_test.go pkg/lensara/*.go
go test ./...
go build -o lensara .
```

The test suite covers red-flag override behavior, water-boundary non-reassurance, replacement drift, hygiene gaps, routine wear load, normalization, endpoint behavior, and Markdown report generation.

## Safety and limitations

Lensara is educational planning software. It does not diagnose keratitis, dry-eye disease, allergy, corneal abrasion, infection, or fitting problems. If you have pain, marked redness, light sensitivity, discharge, sudden blurry vision, injury, chemical exposure, or a persistent foreign-body sensation after lens removal, follow your clinician's instructions and seek professional guidance.
