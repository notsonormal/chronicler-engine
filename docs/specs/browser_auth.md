# Feature Spec: Browser Auth

Endpoint: browser DOM.

## Scenarios

#### Scenario 1: Unauthenticated browser signs in on /login, sees the dashboard with Log out, and logs out back to /login

```gherkin
Given a server started with CHRONICLER_PASSWORD="browser-pass"
When the browser visits /
Then the browser lands on /login with the password form
When the user submits an incorrect password
Then /login shows an error message and stays on /login
When the user submits "browser-pass"
Then the browser lands on / and loads the dashboard
And the header displays the Log out control
When the user activates Log out
Then the browser returns to /login
And visiting / again redirects back to /login
```
