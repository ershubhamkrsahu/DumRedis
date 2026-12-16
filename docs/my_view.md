# My View

I am building my own Redis-like server in Go. I use this document to record substantive changes I make to the project, in my own voice. I leave out minor fixes.

## In-memory key-value store

I implemented a string key-value store backed by a Go map. I can set, get, and delete keys, and my sample program demonstrates setting and reading values.

## Listing keys

I added a way to list all keys in sorted order, so the result is predictable despite Go map iteration order. I also added a test for the ordering and initialized the Go module.

## Store implementation and coverage

I moved the store implementation into its own file and added `Len()` to report how many keys it holds. I expanded the tests to cover empty key lists, setting and getting values, and deleting existing or missing keys.

## Capacity and key validation

I added a configurable maximum number of keys and errors for empty keys, missing keys, and attempts to exceed capacity. I added tests for empty key validation and capacity limits.

## Encoded values and expiring keys

I added a helper that stores values as Base64 text and a separate store that expires keys after a configured duration. The TTL store removes expired keys when I try to read them, and I added tests for reads before and after expiry.

## Store packages and shared interface

I moved the regular and TTL stores into separate packages and defined a shared `Storer` interface so the same helper can use either implementation. I updated the example to use both stores and moved their tests alongside the implementations.

## Logging middleware

I added logging middleware around the key-value store so operations such as get, set, delete, key listing, and length checks are logged while the middleware still satisfies the shared store interface.

## Store metrics

I added middleware that counts store operations and read misses, measures average get and set latency, and prints a metrics report from the example program.
