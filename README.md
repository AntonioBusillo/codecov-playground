# codecov-playground

A small Go repository for exercising Codecov end to end:

- `unit` coverage from every package
- `integration` coverage from a build-tagged test
- three Codecov components (`calc`, `textutil`, `store`)
- two Codecov flags (`unit`, `integration`)
- informational project and patch statuses
- PR comments with header, diff, flags and components

## Local checks

```bash
go test ./...
go test -tags=integration ./integration/...
```
