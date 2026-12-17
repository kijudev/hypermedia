# token

`pkg/token` makes secret random tokens (session cookies, later reset links and API keys) and the hashes stored in their place. The token goes to the user; only its hash goes in the database, so a leaked database or backup can't be used to act as anyone.

| Function            | Returns                                                          |
| ------------------- | ---------------------------------------------------------------- |
| `token.New()`       | 32 random bytes as unpadded base64url, 43 chars, cookie/URL safe |
| `token.Hash(t)`     | SHA-256 of the token, 32 bytes, for a `BLOB` column              |
| `token.Equal(a, b)` | constant-time comparison of two hashes                           |

```go
t := token.New()                // send to the user (cookie, link)
store(token.Hash(t))            // keep only the hash

// later, from the request
s, err := repo.SessionByTokenHash(ctx, token.Hash(cookie.Value))
```

A plain SHA-256 is enough because tokens are long and random. Passwords are short and guessable and need `pkg/password` (Argon2id) instead.

Looking a row up by hash doesn't need `Equal`; use it when comparing a hash you already hold, e.g. a token stored next to a known record.
