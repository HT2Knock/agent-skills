# Benchmark checklist

Use this before you report or act on a performance number: a PR's before and after, a regression claim, or a library choice. Answer each question with evidence from a run, not with a guess about the code.

For a rough number the user asked for, one run is enough. Still check questions 4 and 7, and say it is one run. A choice between options is never a rough number.

## Before the run

- Write the claim in the words you will ship: "export is 30% faster at p50 on the 60k-row set". The questions test that sentence.
- Read the measurement script. Note what it times, counts, and ignores.
- Check the load average and the core count. If the machine is busy, find out why. If you cannot stop the other work, interleave the two sides so both see the same noise, and say so.

## The questions

1. **Why not double?** Name the limiter. Profile in a run you do not report, because profilers slow the work down. If a change did not move the number, the limiter explains why, so find it before you call the change useless.
2. **Was each side tuned?** Run both sides as production runs them: release builds, production flags, the same pool sizes, caches as warm or cold as production sees them, and the same versions and data. If one side runs on defaults, you compared configurations, not implementations.
3. **Did it pass a limit?** Do the arithmetic. Compare bytes per second with disk or network bandwidth, and operations per second times cost per operation with the core count. Removing a piece that takes 10% of the run can make the run at most about 11% faster. A result past a limit measured something else, such as a cache or a bug.
4. **Did it error?** Count failures and non-success responses, and check that outputs are correct, not just present. Rejections are fast; timeouts and retries are slow. If the script does not count errors, add the count.
5. **Does it reproduce?** Run each side at least 5 times, alternating A, B, A, B, so warmup and drift favour neither. Report the median and the range. A gap smaller than the run-to-run variation is no measurable difference.
6. **Does it matter?** Measure the end-to-end path a user waits on, and report the micro result as a share of the whole. A helper that takes 1% of a request can make the request at most 1% faster.
7. **Did the work happen?** Confirm the work ran inside the timed region: the request reached the server, the rows were written, the bytes were read, and the code used the result. Lazy code and timeouts produce numbers for work that never happened.

## Report

- Lead with the verdict: faster, slower, no measurable difference, or inconclusive.
- Give the number, the unit, the run count, the range, and the limiter. Example: "p50 41 ms to 33 ms, median of 7 runs per side, range 32 to 35 ms after, bound by JSON parsing on one core."
- Say inconclusive when you claim a difference but cannot name the limiter, when a side ran untuned, or when you could not check questions 4 and 7. Name the gap.
- Keep a PR body to one primary number. Put the runs and the limiter evidence in a linked notes file.

## In this library

- `blast-radius` decides what the change can break; this checklist decides whether the number is real.
- `diagnosing-bugs` owns the loop that produces the number.
