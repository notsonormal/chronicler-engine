# Build: ask for a password on a private instance

Type: build
Status: open
Blocked by: 09

## Question

Can a private instance stand on the internet without a stranger reading its Games or using its key?

## Context

- The server has no guard today. One password per instance is enough. There are no accounts.
- The Edit Connection form sends the stored API key back to the page. That ends here, for every install.

## Plan

1. A password from the environment turns the guard on. Every route is behind it, images and debug routes too, except the login page and a health check that says nothing.
2. A login page and a session cookie (`HttpOnly`, `Secure`, `SameSite`), with a way to log out. Compare in constant time and slow down repeated wrong tries. Consider the browser's basic login first: it is less code. Say why if it is not enough.
3. The server refuses to start on an address outside this machine without a password. Two exceptions: browser storage mode, and a plain field in the file that allows it.
4. The Connection form shows that a key is stored, but not the key. An empty field keeps it. A separate control removes it.

## Done when

1. A test goes over `server.Routes()` and gets nothing without a login. A new route is covered by itself.
2. No answer of the server holds a stored API key. A test searches every route.
3. Saving a Connection with an empty key field keeps the key.
