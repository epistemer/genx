# Review 0013: amendment A5, a producer runs after named generators

| | |
|---|---|
| Date | 2026-12-02 |
| Reviewer | Gemini 4 Carbon (High), about 203k tokens (Argon isn't offered by agy now). Claude checked each finding against the code before fixing it |
| Scope | The diff of A5 against `main` (code, not the scripts), judged against A5's text in interface.md §13. The review ran in a scratch folder that held only the diff |

## Findings

| # | Finding | Verdict |
|---|---------|---------|
| 1 | Each flush rebuilt the lock from the first `prev` plus only that producer's files, so a second producer's flush dropped the first's lines, and files were written before the lock | Accepted, both: `state.early` accumulates, and the lock is written before the files. `producer_after_flush.txtar` runs two producers, the second failing |
| 2 | A producer with `after` and unknown writes held back no consumers, so a consumer of its domain could run first | Accepted: it holds back every step except its own prerequisites. The reviewer's deadlock-free fix was taken in a simpler form (prerequisites by reachability), plus a relaxed second pass when nothing is ready, found by `producer_after_flush.txtar` (two such producers deadlocked each other's generators) |
| 3 | Leftovers are deleted only at the end, so a generator that stops writing a file leaves it on disk, the producer's type-check fails, `write` never runs, and every run fails the same way | Accepted: the named generators' files that nothing writes any more are deleted (header rule for `.go`) before the producer, and dropped from the lock. The interface's "the next run is clean" was wrong and is gone |
| 4 | `flushAfter` read the path with `ReadFile`, bypassing `onDisk`'s case-folded lookup, so a case-only rename left both files | Accepted: it uses `onDisk`; the old name is a leftover of the same generator and goes first |
| 5 | No test under `internal/run`; `genx check` hides a stale generator output behind the producer's own failure | Accepted for the second: `check` reports the named generators' stale or missing outputs before the producer's `check` runs. The first is covered by two scripts and the plan's unit tests, not by new Go tests under `internal/run` |
| 6 | `cycleError` could name an `after` that isn't on the cycle, and `flushAfter` named every generator for one problem | Accepted: an edge is named only if it leads back to the step, and the preflight problems each name their own step |
