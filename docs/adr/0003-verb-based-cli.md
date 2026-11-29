# A verb-based CLI on the standard-library `flag` package

The CLI has three verbs, one per kind of result: `spectre password <site>`, `spectre login <site>` and `spectre answer <site> [question]`. Upstream's internal terms ("purpose", "scope", "key context") never reach the user. The reference CLI's `-p`/`-C` flags pass in these concepts directly; the verbs say what the user wants instead.

Parsing uses the standard `flag` package with one `FlagSet` per verb, rather than cobra, urfave/cli or kong. The binary is security-sensitive, so every dependency is attack surface, and three verbs with a handful of options don't need a framework.

## Input

- **User name:** `--user`, then `$SPECTRE_USER`, then a prompt. It isn't secret, and typing it on every run is friction.
- **Primary password:** asked for on the controlling terminal without echo. It's never accepted as an argument, which would put it in shell history and the process list. Scripts must opt in with `--password-stdin`, which reads stdin's first line and is refused when stdin is a terminal (it would echo there). stdin isn't read implicitly, because a stray pipe would silently become the primary password.
- **Output:** the result is the only thing on stdout. Prompts go to the terminal, and the key ID (first 8 hex digits) and errors go to stderr.

## Considered options

- **Mirror the reference CLI's flags**, so that its acceptance test script runs unchanged. Rejected: the output stays compatible, and the interface doesn't have to. Compatibility is proved by the test vectors instead.
- **kong:** reconsider it if the CLI grows nested commands, for example user-file management.
- **cobra:** rejected. It brings a large dependency tree for features this tool doesn't need.
