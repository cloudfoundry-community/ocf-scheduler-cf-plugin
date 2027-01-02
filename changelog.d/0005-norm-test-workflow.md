[Chores]
- GitHub Actions runs `make vet`, `make unit-tests` and `make release-all` for each pull request and each merge to `develop`.
- `make security` scans the dependencies for known vulnerabilities and the Git history for secrets. GitHub Actions runs it too.
