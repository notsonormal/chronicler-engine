# Capture: Designing agentic loops (2025-09-30)

URL: https://simonwillison.net/2025/Sep/30/designing-agentic-loops/
Post date: 2025-09-30. Retrieved 2026-11-28. Added to the pack because "Vibe engineering" (2025-10-07) links it for the phrase "designing agentic loops".

- "Coding agents like Claude Code counter this by defaulting to asking you for approval of almost every command that they run. This is kind of tedious, but more importantly, it dramatically reduces their effectiveness at solving problems through brute force."
- "This is so dangerous, but it’s also key to getting the most productive results!"
- The three options: "Run your agent in a secure sandbox", "Use someone else’s computer", "Take a risk!" ... "Most people choose option 3."
- "Coding agents themselves implement various levels of sandboxing, but so far I’ve not seen convincing enough documentation of these to trust them."
- "Try to provide credentials to test or staging environments where any damage can be well contained. If a credential can spend money, set a tight budget limit."
- "The thing to look out for here are problems with clear success criteria where finding a good solution is likely to involve (potentially slightly tedious) trial and error."
- "A common theme in all of these is automated tests."
- "I like to create an AGENTS.md (or equivalent) file with details of packages I think they may need to use."
- On a Fly.io experiment: set up a separate Fly organization "for just this one investigation, set a $5 budget, issued an API key" (same post, as retrieved 2026-11-28).
