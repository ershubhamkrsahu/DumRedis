# My View

I am building my own Redis-like server in Go. I use this document to record substantive changes I make to the project, in my own voice. I leave out minor fixes.

## In-memory key-value store

I implemented a string key-value store backed by a Go map. I can set, get, and delete keys, and my sample program demonstrates setting and reading values.

## Listing keys

I added a way to list all keys in sorted order, so the result is predictable despite Go map iteration order. I also added a test for the ordering and initialized the Go module.
