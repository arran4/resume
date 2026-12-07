# Profile-aware résumé prototype (not production)

A small, runnable Go proof of concept for a typed, renderer-neutral model and explicit selection. The synthetic example is not Arran's actual experience. The existing Typst release path remains unchanged.

```sh
cd prototype
go test ./...
go run . -profile backend -as-of-year 2026 -years 5 < example.json
go run . -profile all -as-of-year 2026 -years 0 < example.json
```

The inclusive five-year cutoff in 2026 is 2022; retain engagements spanning the cutoff and ongoing engagements. Preserve overlapping roles, author-controlled ordering and source facts. Untagged bullets are shared; tagged bullets are selected by profile. The explicit reference year is deterministic. The public general profile and tailored variants should use the same data, with per-application overrides held outside public releases.

## Next design steps

- Add structured partial dates (year or month precision without invented dates), contact details, projects, qualifications, client relationships, bullets, profile emphasis, and validated private/local overrides. Consider a small readable DSL only after the typed model and semantics are stable.
- First compare a custom Typst renderer consuming selected JSON against a Go vector/text renderer. Prefer the simplest backend that supports real text, Unicode mapping, embedded fonts, hyperlinks, metadata, reading order and pagination.
- A4, restrained single-column text flow, compact role/date hierarchy, no decorative skills bars. Allow earlier-career summaries and full history by explicit depth. Design for two pages but don't silently omit evidence or shrink text to fit.
- Validate with text extraction, link annotation and page geometry tests, reproducibility checks and visual review. The password book's raster-only PDF packager is inappropriate for ATS documents; its display-list and layout separation is the reusable design idea.
- Keep tag-triggered release names and the private overlay contract for the approved general PDF. Render tailored variants locally, never publish by default.

This is a deliberately small selection prototype, not a replacement renderer, schema commitment or public content migration.
