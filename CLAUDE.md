# api-changelog

A nice-to-have developer tool, not a core production service: it writes a markdown changelog next to a swagger spec, and a wrong changelog costs a reader some confusion, never data or uptime. Treat it accordingly and skip the hardening and defensive checks a production service would get.

Quality assurance is behaviour tests: `render_test.go` feeds `Render` a base and a head spec and compares the whole markdown output, so a variety of spec diffs each map to the exact changelog expected. Every changelog bug gets a case reproducing that spec shape, so it can't come back. All tests are plain Go unit tests.
