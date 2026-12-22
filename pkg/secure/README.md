# secure

`pkg/secure` makes secure random strings: secret tokens with the hashes stored in their place, and prefixed public IDs. It also hashes passwords (Argon2id), checks them against the password policy, and signs values that travel through the client.

## Tokens

For session cookies, later reset links and API keys. The token goes to the user; only its hash goes in the database, so a leaked database or backup can't be used to act as anyone.

| Function                     | Returns                                                          |
| ---------------------------- | ---------------------------------------------------------------- |
| `secure.GenerateToken()`     | 32 random bytes as unpadded base64url, 43 chars, cookie/URL safe |
| `secure.HashToken(t)`        | SHA-256 of the token, 32 bytes, for a `BLOB` column              |
| `secure.CompareHashes(a, b)` | constant-time comparison of two hashes                           |

```go
t := secure.GenerateToken()     // send to the user (cookie, link)
store(secure.HashToken(t))      // keep only the hash

// later, from the request
s, err := repo.SessionByTokenHash(ctx, secure.HashToken(cookie.Value))
```

A plain SHA-256 is enough because tokens are long and random. Passwords are short and guessable and need Argon2id instead (below).

Looking a row up by hash doesn't need `CompareHashes`; use it when comparing a hash you already hold.

## Signing

For values the client carries and must give back unchanged (the flash cookie, later signed links). A `Signer` derives its own key from the app's secret for one purpose, so a value signed for one use doesn't verify for another.

```go
s, err := secure.NewSigner(secret, "flash") // ErrSecretTooShort under SecretMinLen (32) bytes
v := s.Sign(data)                           // base64url(data) + "." + base64url(HMAC-SHA256)
data, ok := s.Verify(v)                     // ok is false for anything changed
```

Signed, not encrypted: anyone can read the data. Don't put secrets in it.

## IDs

A short type prefix, `_`, and 128 random bits as 26 lowercase base32 characters:

```
usr_hd7x2m4kqpz6w3ybn5rtfvc8ja
```

- The prefix makes IDs readable in logs and catches mixing up types.
- Random, so they reveal no counts or order and are safe in URLs.
- Stored as `TEXT PRIMARY KEY`.

```go
u := User{ID: secure.GenerateID("usr")}

// reject malformed input before it reaches the database
if !secure.CheckID("ses", r.PathValue("id")) {
	return apperr.NotFound("Session not found.")
}
```

### Prefixes

Keep prefixes short, lowercase and unique per type. Add new ones here.

| Prefix | Type    |
| ------ | ------- |
| `usr`  | user    |
| `ses`  | session |
| `job`  | job     |
| `req`  | request |

## Passwords

Argon2id, stored as a PHC string that carries its own parameters:

```
$argon2id$v=19$m=19456,t=2,p=1$<salt>$<hash>
```

```go
pw := secure.NewPasswords(secure.PasswordOptions{}) // zero values: OWASP defaults

hash := pw.Hash(password) // fresh 16-byte salt each time; store the string

ok, needsRehash, err := pw.Verify(password, user.PasswordHash)
if ok && needsRehash {
	// parameters changed since this hash was made: store pw.Hash(password)
}
```

| Option    | Default  | Meaning          |
| --------- | -------- | ---------------- |
| `Memory`  | 19 MiB   | KiB of memory    |
| `Time`    | 2        | passes           |
| `Threads` | 1        | parallelism      |

- Comparison is constant time. A hash that doesn't parse returns `ErrPasswordHash`.
- Raising the options keeps old hashes working: `Verify` uses each hash's own parameters and reports `needsRehash`, so users move to the new ones as they log in.
- Tests can pass tiny options (`Memory: 64, Time: 1`) to stay fast.

### Policy

`CheckPassword(password, email)` follows NIST 800-63B: length only, no composition rules. It returns `""` or a [validate](../validate/README.md) code with params:

```go
code, params := secure.CheckPassword(in.Password, in.Email)
v.Check(code == "", "password", code, params...)
```

| Code                                     | Params | When                                                               |
| ---------------------------------------- | ------ | ------------------------------------------------------------------ |
| `validate.CodeMinLen` (`min_len`)        | `min`  | fewer than 8 characters (`PasswordMinLen`)                         |
| `validate.CodeMaxLen` (`max_len`)        | `max`  | more than 256 characters (`PasswordMaxLen`), keeps hashing cheap   |
| `CodeCommonPassword` (`common`)          |        | in the embedded blocklist, case-insensitive                        |
| `CodeContainsEmail` (`contains_email`)   |        | contains the email's local part (checked when it is 3+ characters) |

The blocklist is `common_passwords.txt`: the SecLists 10k most common passwords (MIT), keeping only those of 8+ characters (shorter ones already fail `min_len`), lowercased. Replace the file to change it.

