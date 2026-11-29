# Spectre

Stateless password derivation: everything a user needs for a site is computed from what they know, and nothing is stored.

User-facing terms come first. Internal terms are for code and design discussion and never appear in the CLI. Upstream's identifiers (`userSecret`, `keyCounter`, `keyContext`, `keyPurpose`) appear only where code maps to the reference implementation or parses its test vectors.

## Language

### What the user gives

**User name**:
The name the user identifies with. Together with the primary password, it decides every result, so a different user name yields unrelated results.
_Avoid_: full name, account

**Primary password**:
The one secret the user remembers. Every result derives from it.
_Avoid_: master password, user secret, passphrase

**Site**:
The canonical name of the service a result is for, usually its domain.
_Avoid_: site name, URL, service, host

**Counter**:
A number, 1 by default, that the user increments to replace a site's password without changing anything else.
_Avoid_: key counter, generation, version

**Question**:
The security question an answer is for. Each distinct question yields a distinct answer for the same site.
_Avoid_: context, key context, hint

### What the user gets

**Password**:
The secret derived for logging in to a site.
_Avoid_: site password, authentication result

**Login**:
A pronounceable login name derived for a site, for users who don't want to reuse one user name everywhere.
_Avoid_: identification, username result

**Answer**:
A pronounceable phrase derived for a site's security question.
_Avoid_: recovery, security answer result

**Key**:
Raw bytes derived for a site to use as a cryptographic key, rather than as text to type.
_Avoid_: derived password, secret

**Label**:
An optional name that gives a site a separate key, such as `ssh` or `backup`.
_Avoid_: context, key context, purpose

**Style**:
The shape of a result, such as `maximum`, `long`, `medium`, `short`, `basic`, `pin`, `name` or `phrase`. Each kind of result has a default style.
_Avoid_: result type, template type, format

**Key ID**:
A short fingerprint shown after the primary password is typed, so the user can spot a typo without the secret being revealed.
_Avoid_: key hash, identicon

### Internal

**Algorithm version**:
Upstream's numbering for revisions of how names are encoded into salts, v0–v3. ghostly implements only v3, so the term appears only when comparing with other clients.
_Avoid_: revision, protocol

**User key**:
The secret 64-byte key derived from the user name and primary password, from which everything else derives.
_Avoid_: master key

**Site key**:
The secret key derived for one site, counter, kind of result and question.
_Avoid_: site seed

**Purpose**:
The internal name for the kind of result (password, login or answer), which selects the scope. Users never see it.
_Avoid_: key purpose, variant

**Scope**:
The fixed string that keeps the salts for passwords, logins and answers apart, for example `com.lyndir.masterpassword`.
_Avoid_: namespace

**Template**:
A pattern of character classes, such as `CvcvnoCvcvCvcv`. A style is a family of templates, and the site key selects one.
_Avoid_: mask, pattern

**Character class**:
A single template letter (`V C v c A a n o x`, or a space) that stands for a fixed set of characters.
_Avoid_: charset
