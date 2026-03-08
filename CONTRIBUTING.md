# Contributing to ProcMan

Thank you for your interest in contributing to ProcMan!

## Development Setup

1. Fork the repository
2. Clone your fork:
```bash
git clone https://github.com/yourusername/procman.git
cd procman
```

3. Install dependencies:
```bash
make install
```

4. Run tests:
```bash
make test
```

5. Run in development mode:
```bash
make dev
```

## Code Structure

- `cmd/` - Application entry points
- `internal/` - Internal packages (not importable)
- `web/` - Frontend templates and assets
- `*.md` - Documentation

## Making Changes

1. Create a feature branch:
```bash
git checkout -b feature/your-feature-name
```

2. Make your changes following the coding standards

3. Add tests for new functionality

4. Run tests:
```bash
go test ./...
```

5. Commit with clear messages:
```bash
git commit -m "Add feature: description"
```

6. Push and create a pull request

## Coding Standards

### Go Code
- Follow standard Go formatting (`gofmt`)
- Use meaningful variable names
- Add comments for exported functions
- Keep functions small and focused
- Handle errors explicitly

### Templates
- Use semantic HTML
- Follow TailwindCSS conventions
- Keep JavaScript minimal
- Use HTMX for dynamic updates

### Commits
- Use present tense ("Add feature" not "Added feature")
- Keep first line under 50 characters
- Add detailed description if needed

## Testing

- Write unit tests for new functions
- Test edge cases
- Ensure tests pass before submitting PR
- Aim for >80% code coverage

## Documentation

- Update README.md for user-facing changes
- Update ARCHITECTURE.md for structural changes
- Add inline comments for complex logic
- Update API documentation

## Pull Request Process

1. Update documentation
2. Add tests
3. Ensure CI passes
4. Request review
5. Address feedback
6. Squash commits if requested

## Bug Reports

Include:
- ProcMan version
- Operating system
- Steps to reproduce
- Expected vs actual behavior
- Relevant logs

## Feature Requests

Include:
- Use case description
- Proposed solution
- Alternative approaches considered
- Willingness to implement

## Questions?

Open an issue with the "question" label.
