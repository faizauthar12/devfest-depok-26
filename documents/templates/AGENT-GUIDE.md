
# Agent guide for PRD and TRD

Read before writing or editing anything in `documents/`.

## Hard rules

- Prose paragraphs stay under 300 characters. Detail goes in tables and diagrams. Check by script; skip tables, headings and code fences.
- No em dash. Use a comma, period, colon or parentheses.
- Ids (`FR-n`, `NFR-n`, `F1`, `N1`) never renumber. New ones go at the end.
- Every TRD requirement row cites a PRD id. Every PRD requirement has an acceptance criterion a tester can run.
- Status is `proposed` until code exists. Never write "as built" or a passing test for unbuilt work.
- Verification says what ran. If nothing ran, say "Nothing has run yet".
- An external fact you did not check (model id, price, URL format, quota) goes under Open items, not in the requirements as truth.
- Name who decides every open item.
- Tag every unverified claim `assumed`, `read in docs (date)` or `ran (date)`. Never write `ran` for something you read. Each open item names a Check by step.
- Success targets nobody measured carry `(assumed)`. Do not turn a guess into a number without a method.
- Record dates as `TBD` until the presenter gives them.
- Every non-goal is a Won't. List it once in the goals and non-goals table, not again as a requirement row.
- Put forced limits (platform, budget, existing system) and unproven assumptions in Constraints and assumptions, not in prose elsewhere.
- Examples use fake data. No tokens, keys, faces or real emails.

## Writing

- Say what happens and who does it. Name screens, buttons and statuses exactly.
- No buzzwords (seamless, powerful, cutting edge, effortless), no invented numbers, no invented user quotes.
- A number needs a source or a way to measure it. Success targets nobody confirmed are marked "proposed".
- Give a reason for each design decision and name the rejected option.

## Facts about libraries

Check the current docs with Context7 before you name a function, option or model id. Record the date you checked in section 8. Reading docs is not running code; say which one happened.

## Same commit

A change to behavior updates its TRD, its PRD, `AGENTS.md` (if a rule moved) and `CHANGELOG.md` together. Flip `Status` and `Last verified` when code lands.

## Check before commit

```sh
python3 - <<'PY'
import glob,re
for f in glob.glob("documents/**/*.md",recursive=True):
    code=False
    for i,l in enumerate(open(f),1):
        if l.startswith("```"): code=not code; continue
        if code or l.startswith(("|","#")): continue
        if len(l.rstrip())>=300 or "\u2014" in l: print(f,i)
PY
```

No output means pass. Also count sections: a PRD has 12 numbered, a TRD has 9.
