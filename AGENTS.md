# Repository instructions

Make atomic Git commits. Each commit should contain one focused, related change. Split unrelated work into separate commits, stage only the files for the current change, and use a commit message that describes that change.

Use the GitHub CLI (`gh`) to inspect and manage pull requests. Before opening a PR, check for an existing PR with the same head and base; use `gh pr create` for new pull requests.

## Working on a GitHub issue

1. Read the issue with `gh issue view <number> --comments`.
2. Switch to `master` and pull the latest changes (`git switch master && git pull`) before creating the branch.
3. Create a new branch from `master`, named after the issue (for example `tailwind-css`).
4. Implement the issue in atomic commits. Reference the issue in the commit that completes it (`Closes #<number>`).
5. Run `go vet ./...`, `go test ./...`, and the Cypress suite (`make ui-test`) against a running game server and UI before pushing.
6. Push the branch and open a PR to `master` with `gh pr create`. Link the issue in the PR description and summarize the change and how it was tested.
