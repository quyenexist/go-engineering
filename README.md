# Go Engineering

A 24-week learning repository for a developer moving from TypeScript into backend ownership.

Start with [W01](modules/W01.md). Before running the lab, predict the printed balance after the copy changes. Run `go run ./labs/w01`, inspect the test and explain why Go copied the struct but the two slices still share storage. Then implement a copy with independent storage and add a regression test.

Use [the roadmap](ROADMAP.md) to select the next experiment. Budget one hour for reading, one for the lab, three for the matching go-ledger ticket and one for review. If a test still fails, keep the week open. Record evidence in [progress](PROGRESS.md).

Use a supported Go toolchain, Make and a C compiler for race checks. Run `make check` before each pull request. Work on branches such as `learn/w01-values`. Keep experiments isolated and commit only passing tests to main.

Every four weeks, demonstrate the last four acceptance checks and defend one design choice. Optional release tags in go-ledger are v0.1.0 through v0.5.0, then v1.0.0 after the final demo.
