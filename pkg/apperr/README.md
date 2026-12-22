# apperr

`pkg/apperr` is the one error type the app returns when an error should reach the user. It carries:

| Field     | Purpose                                                                  |
| --------- | ------------------------------------------------------------------------ |
| `Kind`    | category from a closed set; decides the response (status code, toast, …) |
| `Message` | text that is safe to show the user; may be empty                         |
| `Fields`  | per-field problems as codes with parameters, in form order               |
| `Err`     | the underlying cause; logged, never shown                                |

Rules:

- Any error that is not an `*apperr.Error` counts as `KindInternal`. Forgetting to wrap fails safe: the user sees a generic message, details stay in the logs.
- `apperr` knows nothing about HTTP. Mapping kinds to status codes lives in the web layer, in one place: `web.Status` ([web](../web/README.md#errors)).
- Never put internal details (SQL, paths, IDs of other users) in `Message`.

## Kinds

| Kind               | Factory                   | Use for                                   |
| ------------------ | ------------------------- | ----------------------------------------- |
| `KindInternal`     | `Internal(msg)`           | bugs and unexpected failures (zero value) |
| `KindInvalid`      | `Invalid(msg, fields...)` | bad input                                 |
| `KindNotFound`     | `NotFound(msg)`           | missing resource                          |
| `KindConflict`     | `Conflict(msg)`           | duplicate or stale state                  |
| `KindUnauthorized` | `Unauthorized(msg)`       | not signed in                             |
| `KindForbidden`    | `Forbidden(msg)`          | signed in, not allowed                    |
| `KindUnavailable`  | `Unavailable(msg)`        | dependency down, try later                |
| `KindRateLimited`  | `RateLimited(msg)`        | too many requests                         |

`New(kind, msg)` builds any kind. `Kind.String()` gives `not_found`, `rate_limited`, … for logs.

## Creating errors

```go
// Plain
return apperr.Forbidden("You can't edit this post.")

// With a cause: Wrap returns a copy, so shared values stay untouched
post, err := q.GetPost(ctx, id)
if errors.Is(err, sql.ErrNoRows) {
	return apperr.NotFound("Post not found.").Wrap(err)
}

// Context from lower layers is still plain fmt.Errorf
return fmt.Errorf("posts.publish: %w", err)
```

## Field errors

Field problems are a code plus key/value params (like `slog`), so text is produced, and later translated, where it is rendered. `Field` is a dot path for nested input: `address.city`, `items.0.name`.

For forms, use [validate](../validate/README.md). By hand:

```go
return apperr.Invalid("Start date must be before end date.",
	apperr.Field("email", "required"),
	apperr.Field("name", "min_len", "min", 3),
)
```

Or collect them with `apperr.Fields` (what `validate` uses underneath):

```go
var fs apperr.Fields
fs.Add("email", "required")
fs.Has("email")              // true
return fs.Err("Fix the form.") // nil when empty, else Invalid
```

`Message` holds problems with the input as a whole; `Fields` holds problems with single inputs. A rule spanning several inputs can add a `Field` for each.

## JSON

`FieldError` marshals as `{"field": "items.0.name", "code": "min_len", "params": {"min": 3}}` (`params` omitted when empty). There is no built-in text: whoever renders the error (a template, or the client) picks the wording. Translation will be its own package later. Never put user input in params.

## Inspecting errors

All of these look through wrapped errors (`fmt.Errorf("…: %w", err)`):

```go
apperr.KindOf(err)                  // Kind; KindInternal if none
apperr.Is(err, apperr.KindNotFound) // bool
if e, ok := apperr.As(err); ok {    // full *Error
	for _, f := range e.Fields { … }
}
errors.Is(err, sql.ErrNoRows)       // the cause stays reachable via Unwrap
```

`Error()` is the log form:

```
posts.get: not_found: Post not found.: sql: no rows in result set
invalid: Start date must be before end date. [email:required, name:min_len]
```
