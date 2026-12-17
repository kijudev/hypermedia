# id

`pkg/id` makes prefixed random IDs: a short type prefix, `_`, and 128 random bits as 26 lowercase base32 characters.

```
usr_hd7x2m4kqpz6w3ybn5rtfvc8ja
```

- The prefix makes IDs readable in logs and catches mixing up types.
- Random, so they reveal no counts or order and are safe in URLs.
- Stored as `TEXT PRIMARY KEY`.

```go
u := User{ID: id.New("usr")}

// reject malformed input before it reaches the database
if !id.Valid("ses", r.PathValue("id")) {
	return apperr.NotFound("Session not found.")
}
```

## Prefixes

Keep prefixes short, lowercase and unique per type. Add new ones here.

| Prefix | Type    |
| ------ | ------- |
| `usr`  | user    |
| `ses`  | session |
| `job`  | job     |
