# Chapter 4 — TypeScript Deep Dive + React/Vue Basics

Workable code from the Chapter 4 manuscript, organized for local runs and publisher delivery.

## Layout

| Path | Chapter topic |
|------|----------------|
| `examples/` | Strict TS fundamentals: generics, unions, type guards, Zod validation |
| `go-contracts/` | Go `User` JSON contract matching the TypeScript frontend model |
| `react-app/` | React + TypeScript: props, state, reducer auth, `useFetch`, Todo app |
| `vue-app/` | Vue + TypeScript: `ref`/`computed`, `useAuth` composable, Todo app |

## Run

From this `chapter-04/` directory:

```powershell
# TypeScript fundamentals
cd examples
npm install
npm test
npm run typecheck

# Go / TypeScript shared contract API
cd ..\go-contracts
go test ./...
go run ./cmd/api
# http://localhost:8090/api/users/1

# React demo
cd ..\react-app
npm install
npm run dev

# Vue demo
cd ..\vue-app
npm install
npm run dev
```

## Notes

- Chapter snippets were reassembled into packages that typecheck and run.
- React and Vue share the same `Todo` / `User` shapes to mirror the chapter's shared-domain-model story.
- Zod is used in `examples/` for the runtime-validation section.
