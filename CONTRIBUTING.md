# Contributing to fyne-autodpi

Thank you for your interest in contributing to fyne-autodpi! This document provides guidelines and instructions for contributing.

## Getting Started

1. **Fork the repository**
   ```bash
   # Click "Fork" on GitHub, then clone your fork
   git clone https://github.com/YOUR_USERNAME/fyne-autodpi.git
   cd fyne-autodpi
   ```

2. **Set up development environment**
   ```bash
   # Install dependencies
   go mod download

   # Run tests to verify everything works
   make test
   ```

3. **Create a feature branch**
   ```bash
   git checkout -b feature/your-feature-name
   ```

## Development Guidelines

### Code Style

- Follow standard Go formatting: `make fmt`
- Write clear, self-documenting code
- Add comments for exported functions (GoDoc style)
- Keep functions focused and small

### Testing

- **Always add tests** for new functionality
- Maintain or improve test coverage
- Run tests before committing: `make test`
- Run benchmarks for performance-critical changes: `make bench`

### Commit Messages

Use clear, descriptive commit messages:

```
Add support for XYZ detection method

- Implement XYZ detection for Linux
- Add tests for XYZ detection
- Update documentation
```

## Making Changes

### Adding New Detection Methods

If you want to add a new DPI detection method:

1. Add the detection function in `autodpi.go`:
   ```go
   // detectNewMethod detects DPI using new method
   func detectNewMethod(opts Options) float64 {
       // Implementation
       if opts.Verbose {
           fmt.Printf("autodpi: Detected scale via NewMethod: %.2f\n", scale)
       }
       return scale
   }
   ```

2. Add it to the detection priority in `DetectWithOptions()`

3. Write tests in `autodpi_test.go`

4. Update README.md with the new method

### Adding Examples

New examples are welcome! Structure:

```
examples/
  your-example/
    main.go
    README.md (optional, if complex)
```

### Documentation

- Update README.md for user-facing changes
- Update GoDoc comments for API changes
- Add examples for new features
- Keep documentation clear and concise

## Testing

### Running Tests

```bash
# All tests
make test

# With coverage
make coverage

# Benchmarks
make bench
```

### Test Coverage

- Aim for >80% coverage for new code
- Test both success and error paths
- Test edge cases (invalid inputs, bounds, etc.)

### Platform-Specific Testing

If possible, test on:
- Linux (X11 and Wayland)
- Windows
- macOS

If you can't test on all platforms, mention this in your PR.

## Pull Request Process

1. **Before submitting**:
   - Run `make test` - all tests must pass
   - Run `make fmt` - code must be formatted
   - Update documentation if needed
   - Add examples if introducing new features

2. **Submit PR**:
   - Write a clear title and description
   - Reference any related issues
   - Explain what changed and why
   - List any breaking changes

3. **PR Review**:
   - Address reviewer feedback
   - Keep the PR focused on one feature/fix
   - Squash commits if requested

## Code Review Checklist

Before requesting review, check:

- [ ] Tests pass: `make test`
- [ ] Code is formatted: `make fmt`
- [ ] Documentation updated
- [ ] Examples added (if applicable)
- [ ] No breaking changes (or clearly documented)
- [ ] Platform compatibility considered

## Bug Reports

Good bug reports include:

1. **Environment**:
   - OS and version
   - Go version
   - Fyne version

2. **Steps to reproduce**:
   - Minimal code example
   - Expected behavior
   - Actual behavior

3. **Debug info**:
   - Output from `MustApplyVerbose()`
   - System DPI settings
   - FYNE_SCALE value

## Feature Requests

Feature requests should include:

1. **Use case**: What problem does this solve?
2. **Proposed solution**: How should it work?
3. **Alternatives**: What other approaches did you consider?
4. **Compatibility**: Any breaking changes?

## Questions?

- Open an issue for questions
- Check existing issues first
- Be respectful and constructive

## License

By contributing, you agree that your contributions will be licensed under the MIT License.

## Thank You!

Every contribution, no matter how small, is appreciated. Thank you for helping make fyne-autodpi better!
