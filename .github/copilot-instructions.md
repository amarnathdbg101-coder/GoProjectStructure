# GitHub Copilot & Coding Assistant Instructions

Follow these architectural standards:
1. Use 3-tier layering: Handler -> Service -> Repository -> `*sql.DB`, connected and managed with `gox/dbx`.
2. Format responses with `pkg/response` (`Success`, `Created`, `Error`).
3. Decode JSON with `response.DecodeJSON(w, r, &dest, 1048576)`.
4. Validate structs with `validate:"..."` tags using `pkg/validator`.
5. Write raw parameterized SQL queries with `$1, $2` (no ORM).
6. Use `middleware.RequireAuth(cfg.JWTSecret.Reveal())` for protected routes.
7. Use the sibling `../Library` module for shared helpers; do not duplicate its functionality.
