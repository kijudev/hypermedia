// Package secure makes secure random strings: secret tokens (session
// cookies, reset links, API keys) with the hashes stored in their place, and
// prefixed public IDs like "usr_hd7x2m4kqpz6w3ybn5rtfvc8ja". It also hashes
// passwords with Argon2id and checks them against the password policy.
package secure
