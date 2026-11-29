# The product is named ghostly

Up to v0.1.1 the project was `spectre-go`, and its binary was `spectre`, the same name as the official Spectre CLI. Upstream's licence withholds rights to "Spectre's trademarks". Whether the name is registered couldn't be confirmed, but using it as our own product's name went beyond describing compatibility, and the binary clashed with the official one. From v0.2.0, the repo, Go module, binary, environment variables and release assets are all named **ghostly**.

"Spectre" now names only the algorithm we're compatible with: the `internal/spectre` package, `docs/algorithm.md`, `GLOSSARY.md`, the vendored vectors and the salt scopes. That's a description of compatibility, and it keeps the code easy to map to the reference implementation.

## Consequences

- ADRs 0001–0008 are historical and keep the old names. In them, read `spectre <verb>` as `ghostly <verb>`, `SPECTRE_USER` as `GHOSTLY_USER`, and `spectre-go` as ghostly.
- The GitHub repo was renamed rather than recreated, so its settings, rulesets, history and old URLs carried over (GitHub redirects them). v0.1.x stays available at the old module path, and new versions exist only at `github.com/MistakesByDesign/ghostly`.
- v0.1.x attestations name `MistakesByDesign/spectre-go` in their signer, so they verify with `--owner MistakesByDesign`, not `--repo`.
