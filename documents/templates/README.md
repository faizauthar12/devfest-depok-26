# Document templates

Copy a template, rename it `NN-short-name.md`, fill every section. Agents: read this file and `AGENTS.md` before writing any PRD or TRD.

## Shape

- PRD: overview, problem, goals and non-goals, users, behavior, stories, requirements with permanent ids, constraints and assumptions, metrics, scope, decisions, open questions. Twelve sections.
- TRD: eight to nine sections adapted from [arc42](https://arc42.org) (goals, constraints, solution strategy, runtime view, quality, risks), each requirement mapped to a PRD id.
- Pairing: PRD-NN pairs with TRD-NN. Ids never renumber.
- Honesty: status says what exists, verification says what ran, unchecked facts sit under open items.

## Files

| File | Use |
|---|---|
| [PRD-TEMPLATE.md](PRD-TEMPLATE.md) | Product side: what, for whom, how we know it worked |
| [TRD-TEMPLATE.md](TRD-TEMPLATE.md) | Engineering side: how, interfaces, failure, proof |
| [AGENT-GUIDE.md](AGENT-GUIDE.md) | Rules an agent follows when it writes or edits either |

## Order of work

1. Grill the open decisions until the design tree is settled.
2. Write the PRD. Ids are final once written.
3. Write the TRD. Every `F` and `N` row cites a PRD id.
4. Check against the guide, run the paragraph check, then commit.
