# Contributing to TheAloneTeam Management Bot

Thank you for contributing!

## Local Development

1. Fork the repository and create a feature branch:
   ```bash
   git checkout -b feat/your-feature
   ```
2. Copy `.env.example` to `.env` and fill in your credentials.
3. Run tests and linter:
   ```bash
   go vet ./...
   go test -v -race ./...
   ```
4. Open a Pull Request with a clear description of your changes.
