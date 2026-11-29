# A verb-based CLI on the standard-library `flag` package

The CLI has three verbs, one per kind of result: `spectre password <site>`, `spectre login <site>` and `spectre answer <site> [question]`. Upstream's internal terms ("purpose", "scope", "key context") never reach the user. The reference CLI's `-p`/`-C` flags pass in these concepts directly; the verbs say what the user wants instead.

Parsing uses the standard `flag` package with one `FlagSet` per verb, rather than cobra, urfave/cli or kong. The binary is security-sensitive, so every dependency is attack surface, and three verbs with a handful of options don't need a framework.

## Considered options

- **Mirror the reference CLI's flags**, so that its acceptance test script runs unchanged. Rejected: the output stays compatible, and the interface doesn't have to. Compatibility is proved by the test vectors instead.
- **kong:** reconsider it if the CLI grows nested commands, for example user-file management.
- **cobra:** rejected. It brings a large dependency tree for features this tool doesn't need.
