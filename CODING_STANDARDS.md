# Coding standards

Read during review, by the `reviewer` agent and by people. Each rule is a judgement call no linter makes; mechanical rules live in `make check` instead. Terms follow `GLOSSARY.md`.

## Output compatibility

- **Byte-exact results.** Every password, login, answer and key matches the reference for the same inputs. A change to `internal/spectre/` is covered by a vector in `testdata/spectre_tests.xml` or, for keys, `testdata/derived_keys.json`; name any changed behaviour that no case covers.
- **Encoding.** The rules in `.claude/rules/algorithm.md` hold exactly: byte-length prefixes, big-endian integers, no terminators, scopes, and template and character-class order. A refactor changes no output byte.
- **Docs follow the code.** `docs/algorithm.md` describes what the code does; a behaviour change updates it in the same diff.

## Secrets

- **Secrets stay put.** A primary password, user key, site key or derived key reaches no log, error string, panic, `fmt` verb on a struct, or stderr. Trace each one from where it's read or derived to where it's dropped.
- **Test output too.** Failure messages name the case and the check, not secret values or results derived from them. Compare in the assertion; report without echoing.
- **Zero values are safe.** A zero-value type holding key material refuses to derive rather than deriving from zeros.

## The terminal

- **Validate before asking.** Every usage error and every refusal happens before the first prompt. Check that the order holds across `parse`, `run` and `derive`.
- **Nothing echoes a secret.** Input read in normal mode from a terminal never carries the primary password.
- **Nothing garbles the terminal.** Raw bytes never reach a terminal stdout, and echo is restored on every signal that can interrupt a prompt.
- **One stream per job.** The result alone goes to stdout; prompts go to the terminal; the key ID and errors go to stderr, with one `ghostly:` prefix.

## Tests

- **Expected values come from outside the code.** The vectors, libsodium output, or a worked example — never recomputed the way the code computes them.
- **A refusal test asserts its reason.** A test that expects failure checks the specific error, so it can't pass because something else failed first.
