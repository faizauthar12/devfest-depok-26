# Document templates

Copy a template, rename it `NN-short-name.md`, fill every section. Agents: read this file and `AGENTS.md` before writing any PRD or TRD.

## Where the template comes from

One house style, merged from four repos. Each line says what we kept.

| Source | Kept |
|---|---|
| `thipostable/thispatchable`, `terraform` | Eight-section TRD skeleton, `Status` and `Code` header, an "As built" rule, one TRD per Terraform concern |
| `telemtry/backend` | PRD pairs with TRD by number, `FR-n` and `NFR-n` ids that never renumber, "Options considered" with a chosen column, same-commit rule |
| `SayaKaya` PRD and TRD | PRD Problem, Owner and Source, user stories, priority and acceptance criteria, success metrics, "How it works today", PRD column in the TRD, open items with who decides |
| `SayaKaya/themis` | Flat JSON responses, `Last verified` plus code paths, verification states what ran, known deviations listed |

Not copied: the `[TD-BE]` task doc, a changelog for every doc, and the Notion-style export layout.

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
