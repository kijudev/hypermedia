# secure

`pkg/secure` makes secure random strings: secret tokens with the hashes stored in their place, and prefixed public IDs.

## Tokens

For session cookies, later reset links and API keys. The token goes to the user; only its hash goes in the database, so a leaked database or backup can't be used to act as anyone.

| Function              | Returns                                                          |
| --------------------- | ---------------------------------------------------------------- |
| `secure.Token()`      | 32 random bytes as unpadded base64url, 43 chars, cookie/URL safe |
| `secure.HashToken(t)` | SHA-256 of the token, 32 bytes, for a `BLOB` column              |
| `secure.Equal(a, b)`  | constant-time comparison of two hashes                           |

```go
t := secure.Token()             // send to the user (cookie, link)
store(secure.HashToken(t))      // keep only the hash

// later, from the request
s, err := repo.SessionByTokenHash(ctx, secure.HashToken(cookie.Value))
```

A plain SHA-256 is enough because tokens are long and random. Passwords are short and guessable and need `pkg/password` (Argon2id) instead.

Looking a row up by hash doesn't need `Equal`; use it when comparing a hash you already hold.

## IDs

A short type prefix, `_`, and 128 random bits as 26 lowercase base32 characters:

```
usr_hd7x2m4kqpz6w3ybn5rtfvc8ja
```

- The prefix makes IDs readable in logs and catches mixing up types.
- Random, so they reveal no counts or order and are safe in URLs.
- Stored as `TEXT PRIMARY KEY`.

```go
u := User{ID: secure.ID("usr")}

// reject malformed input before it reaches the database
if !secure.ValidID("ses", r.PathValue("id")) {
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
