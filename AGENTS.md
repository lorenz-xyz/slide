# Repository instructions

Make atomic Git commits. Each commit should contain one focused, related change. Split unrelated work into separate commits, stage only the files for the current change, and use a commit message that describes that change.

Use the GitHub CLI (`gh`) to inspect and manage pull requests. Before opening a PR, check for an existing PR with the same head and base; use `gh pr create` for new pull requests.

## Branch names

New branches must be named `feature/<github-username>/<issue-nr>_<issue-name>`, for example `feature/lorenz-xyz/2_ban-use-effect`. Use the GitHub username of the person working on the issue (`gh api user --jq .login`) and a short kebab-case version of the issue title. The `feature-branch` ruleset on GitHub rejects creating any other branch, except `master` and `pr-screenshots`, so every branch needs an issue.

Only create a branch when it is linked to a GitHub issue, and create one branch per issue. Do not create a branch for work without an issue or a second branch for the same issue. If there is a strong argument for an additional branch, bring it up in the conversation and wait for approval instead of creating it.

Small side changes that don't need their own issue, such as tweaks to `AGENTS.md`, can be committed on the branch that is currently checked out, as a separate atomic commit. The one-branch-per-issue rule is there to prevent unnecessary branches, not to block small fixes.

## Working on a GitHub issue

Start every new issue in a fresh context. Before starting work on a new issue, ask the user to clear the conversation (for example with `/clear` in Claude Code) and wait until they have.

1. Read the issue with `gh issue view <number> --comments`.
2. Switch to `master` and pull the latest changes (`git switch master && git pull`) before creating the branch.
3. Create a new branch from `master` named as described in "Branch names" (for example `feature/lorenz-xyz/5_tailwind-css`).
4. Implement the issue in atomic commits. Reference the issue in the commit that completes it (`Closes #<number>`).
5. Run `go vet ./...`, `go test ./...`, and the Cypress suite (`make ui-test`) against a running game server and UI before pushing.
6. Take screenshots of the main page and, where possible, of every part of the UI the change affects. For visual changes, capture the same views on `master` (before) and on the branch (after). Save them in `tmp/screenshots/<branch>/` in the project root; `tmp/` is gitignored.
7. Push the branch and open a PR to `master` with `gh pr create`. Link the issue in the PR description and summarize the change and how it was tested.
8. Upload the screenshots to the `pr-screenshots` branch under `<branch>/` (never merge that branch) and embed them in the PR description with `https://raw.githubusercontent.com/lorenz-xyz/slide/pr-screenshots/<branch>/<file>.png` URLs.
