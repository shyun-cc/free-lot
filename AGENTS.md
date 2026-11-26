# Repository guide

- Keep `docs/` for the public user manual. Authorized maintainers keep internal requirements, architecture and decisions in the private Gitea repository `shw-documents/free-lot`.
- One installation owns multiple parking lots. Scope lot-owned reads and writes by `lot_id`, and use composite foreign keys for references between lot-owned rows.
- Keep fees in integer minor currency units, energy in whole watt-hours, and effective periods as explicit timestamps.
- Reuse public `shw-gf-lib` components. Keep dependencies, images and CI usable from a clean public checkout.
- Keep each numbered migration scoped to one table or other schema object and its indexes or constraints. Keep applied migrations immutable and make data changes through explicit commands.
- Run `gofmt`, `go vet ./...` and `go test ./...`. Use a disposable PostgreSQL database for tests that set `FREE_LOT_TEST_DATABASE_URL`.
- Keep credentials and private endpoints out of the repository. Update the three README editions together when setup or API usage changes.
