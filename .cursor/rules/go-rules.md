# Go Project Rules for Cursor

## Code Style & Formatting
- Always use `gofmt` formatting
- Use `goimports` for import organization
- Follow standard Go naming conventions (camelCase for private, PascalCase for public)
- Keep line length under 100 characters when possible
- Use meaningful variable and function names

## Project Structure
- Follow standard Go project layout:
  - `/cmd` for main applications
  - `/pkg` for public libraries
  - `/internal` for private code
  - `/api` for API definitions
- Keep `main.go` minimal, move business logic to packages
- One package per directory
- Package names should match directory names

## Error Handling
- Always handle errors explicitly
- Don't ignore errors with `_`
- Use descriptive error messages
- Wrap errors with context using `fmt.Errorf` or `errors.Wrap`
- Return errors as the last return value

## Functions & Methods
- Keep functions small and focused (single responsibility)
- Use early returns to reduce nesting
- Prefer receiver methods over utility functions when appropriate
- Use pointer receivers for methods that modify the receiver or for large structs

## Variables & Constants
- Declare variables close to where they're used
- Use `const` for values that don't change
- Group related constants in blocks
- Initialize variables at declaration when possible

## Imports
- Group imports: standard library, third-party, local packages
- Don't import packages you don't use
- Use dot imports sparingly (only for testing packages)
- Prefer explicit package names over aliases unless necessary

## Comments & Documentation
- Write godoc comments for all exported functions, types, and constants
- Start comments with the name of the thing being described
- Use `//` for single-line comments, `/* */` for block comments
- Explain the "why" not just the "what"

## Testing
- Write tests for all public functions
- Use table-driven tests for multiple test cases
- Test file names should end with `_test.go`
- Use descriptive test function names: `TestFunctionName_Scenario`
- Use `t.Helper()` in test helper functions

## Concurrency
- Use channels for communication between goroutines
- Always handle goroutine cleanup and cancellation
- Use `sync.WaitGroup` for waiting on multiple goroutines
- Prefer `context.Context` for cancellation and timeouts

## Performance
- Use `make()` with capacity when the size is known
- Prefer slices over arrays for function parameters
- Use string builder for multiple string concatenations
- Profile before optimizing

## Dependencies
- Keep dependencies minimal
- Use `go mod tidy` regularly
- Pin major versions in go.mod
- Avoid circular dependencies

## Security
- Validate all inputs
- Use `crypto/rand` for random numbers, not `math/rand`
- Don't log sensitive information
- Use HTTPS for all external communications

## Code Generation
- When suggesting code, prefer idiomatic Go patterns
- Use interfaces for abstraction and testing
- Implement the `Stringer` interface for custom types when appropriate
- Use embedding instead of inheritance