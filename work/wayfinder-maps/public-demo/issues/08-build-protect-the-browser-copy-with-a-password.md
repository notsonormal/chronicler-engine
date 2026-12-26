# Build: protect the browser copy with a password

Type: build
Status: open
Blocked by: 07

## Question

Can a player keep other people who use his computer from reading his Games and keys?

## Context

- It is optional. A player who sets no password never sees the unlock screen. It does not hold up the demo.
- It is not the password of a private instance ([ticket 10](10-build-ask-for-a-password-on-a-private-instance.md)). The two must not look alike on the screen.

## Plan

1. The Settings tab has a section "Protect my saved Games": set, change and remove the password. It says that nobody can recover it.
2. Before the dashboard opens, a locked browser shows "Your Games are locked", a password field, **Unlock** and **Forget everything**.
3. One unlock lasts until the last Chronicler tab of that browser closes. A reload does not ask again. Browsers have no simple event for the last tab, so the design must say how it does this without storing the key where it stays.
4. Encrypt in the page with the browser's own Web Crypto. Derive the key slowly, with a random salt. Use authenticated encryption, with a new nonce for each write. Write no cipher of our own. The password never goes to the server.
5. With a password, API keys are saved too, encrypted.
6. Setting, changing or removing it converts the whole save, or nothing.

## Failure modes

- The tab closes in the middle of a conversion. The old save must still open.
- Web Crypto needs HTTPS or `localhost`. On another plain address, the section says why it is off.

## Done when

1. With a password set, no story text, name or key is readable in IndexedDB. A test searches it.
2. A wrong password opens nothing and destroys nothing.
3. The claim on the screen is true: it protects the save, not a computer that is unlocked and in use. The model provider and the running server still see the prompts.
4. **Outside check:** a `strong-reviewer` reads the design of the encryption before the build.
