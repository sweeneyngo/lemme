# lemme

A **spaced-repetition trainer for the NeetCode 150**.
Work through the 150 problems on an SM-2 schedule — review what's due, get fed new material weighted toward the categories that matter most, and let the app decide what to show you next.

lemme keeps a small amount of per-problem state (interval, ease, repetitions, due date), picks each session with a scheduler that prioritizes overdue reviews and tops up with new problems via weighted round-robin, and rolls the day over at a fixed 8:00 AM PST boundary.

The whole thing ships as a single Go binary: the API and the built Vue frontend are embedded together, so there's one artifact to run and deploy.

## How it works

- **SM-2 scheduling.** Grading a problem `Forgot / Hard / Good / Easy` maps to SM-2 quality values. Passing grades grow the interval `1 → 6 → interval × ease`; a lapse resets it. Due dates snap to the next 8:00 AM PST day boundary rather than a rolling 24 hours.
- **Weighted selection.** Each category gets a weight of `avgDifficulty × popularity`, normalized to sum to 1. A session fills with the most-overdue reviews first, then tops up with unseen problems drawn by a deterministic smooth weighted round-robin over those weights.
- **Local, file-backed state.** Mutable scheduling state lives in a JSON file (`problems.json`); the static 150-problem catalog lives in code. Everything is served from one process.

---

## Installation

Clone the repo and install dependencies:

```bash
git clone https://github.com/sweeneyngo/lemme.git
cd lemme
(cd backend && go build ./...)
(cd frontend && npm install)
```

## Usage

Run the two dev servers — the Go API and the Vite frontend — then open the app:

```bash
# 1. backend API on :8080
cd backend
go run .

# 2. frontend on :5173 (proxies /due and /review to :8080)
cd frontend
npm run dev
```

Open http://localhost:5173 and grade the cards. Each grade schedules the next review and immediately pulls the following problem.

The server is configured via environment variables:

```
LEMME_ADDR          Address to listen on (default ":8080")
LEMME_DATA          Path to the state file (default "problems.json")
LEMME_CORS_ORIGIN   Allowed CORS origin; set when the frontend is hosted
                    separately (e.g. GitHub Pages). Unset = same-origin only.
```

The API has three endpoints:

```
GET  /health           Liveness check.
GET  /due              Today's session: up to 3 problems, plus the next reset time.
POST /review/{id}      Body: { "grade": "forgot" | "hard" | "good" | "easy" }
                       Applies SM-2, persists, returns the updated problem.
```

Example:

```bash
$ curl -s localhost:8080/due
{
  "problems": [
    {
      "id": "anagram-groups",
      "title": "Group Anagrams",
      "category": "Arrays & Hashing",
      "difficulty": "Medium",
      "url": "https://neetcode.io/problems/anagram-groups",
      "state": { "interval": 0, "ease": 2.5, "reps": 0, "due": "…", "lastReviewed": "0001-01-01T00:00:00Z" }
    }
  ],
  "resetLabel": "8:00 AM PST"
}

$ curl -s localhost:8080/review/anagram-groups \
    -H 'Content-Type: application/json' \
    -d '{"grade":"good"}'
{ "id": "anagram-groups", …, "state": { "interval": 1, "ease": 2.5, "reps": 1, "due": "…" } }
```

## Building

### Prerequisites

- [Go 1.24](https://go.dev/dl/) or later.
- [Node 22](https://nodejs.org/) or later.

```bash
git clone https://github.com/sweeneyngo/lemme.git
cd lemme
(cd frontend && npm install && npm run build)  # static frontend → backend/dist
(cd backend && go build -o lemme .)            # single binary with the UI embedded
```

The frontend must be built first: Vite writes to `backend/dist`, which the Go binary embeds via `//go:embed`, so `go build` needs it present.

## Deployment

The backend (API + embedded UI) deploys to Fly.io from the `Dockerfile`:

```bash
fly volumes create lemme_data --region sjc --size 1   # once, for problems.json
fly deploy
```

Optionally, the frontend is also published to GitHub Pages as a static site pointing at the Fly API — set the `VITE_API_BASE` repository variable to the Fly URL, and `LEMME_CORS_ORIGIN` on the Fly app to the Pages origin. Both deploys run from GitHub Actions on push to `main`.
