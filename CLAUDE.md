# genx

See README.md for what this repository holds.

## Skills

- This package's skill is `.claude/skills/genx/SKILL.md` and neozp's design rules are `.claude/skills/neozp/SKILL.md`; Claude Code loads both in every session here, on a laptop or in the cloud. Identical copies for agy are in `.agents/skills/`, and `GEMINI.md` points Gemini to them. CI fails when the copies differ.
- Update this package's skill in the same pull request as any public API change, and copy it to `.agents/skills/genx/`. `.claude/skills/neozp/` is vendored from epistemer/neozp: change it there.
