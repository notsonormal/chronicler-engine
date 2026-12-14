# Rung 2: Structural views and diagrams

## Choose the view

Pick the smallest view that makes the point clear. Combine two views when they answer different parts of the same question, keeping only the files, calls, states, and boundaries that matter.

| Content | View | Output form |
|---|---|---|
| Logic or an algorithm | Pseudocode | `text` fence |
| Runtime control flow | Call tree | `text` fence |
| UI structure, state, and module boundaries | Component tree | `tsx` or `text` fence |
| File responsibility or a broad refactor | Shallow file tree | `text` fence |
| What changes against an existing shape | Diff (component, file tree, call tree, or control flow) | `diff` fence |
| New code where most of the block is new or order or ownership matters | Whole code block | language fence |
| Steps and branches | Flowchart | Mermaid `flowchart LR` or `flowchart TD` |
| Parties exchanging messages | Sequence diagram | Mermaid `sequenceDiagram` |
| Transitions between states | State diagram | Mermaid `stateDiagram-v2` |
| Containment or causal chain | Hierarchy or causal graph | Mermaid `flowchart` with verb edge labels |
| Options compared across criteria | Comparison table | Markdown table |
| Dense layout, color, or visual UI comparison | Single-file SVG or HTML | See [`level-3-html.md`](level-3-html.md) |

Terminal chat and `<details>` fold-outs do not render Mermaid graphically. In those views, use ASCII trees, `diff` blocks, pseudocode, or Markdown tables inline. Move graphical diagrams to a single-file HTML page when visual layout matters.

## Code-shape views

- **Pseudocode** for logic or an algorithm:

```text
on(save)
  if content is unchanged
    return cached result
  write new content
  return fresh result
```

- **Call tree** for runtime control flow:

```text
submitForm
  createSession
    persistPrompt
    launchAgent
  navigateToSession
```

- **Component tree** for UI structure, state, and module boundaries:

```tsx
<SessionPage> (apps/example/src/routes/session.tsx)
  useSessionEvents()
  <SessionToolbar>
    <RunSkillButton> (packages/ui)
```

- **Shallow file tree** for file responsibility or refactor boundaries:

```text
src/
├── commands/       # parses user actions
├── sessions/       # owns session state
└── transport/      # sends API requests
```

- **`diff` blocks** when the point is what changes and the surrounding shape already exists. Match the diff shape to the topic:

Component change:

```diff
 <SessionPage>
   useSessionEvents()
   <SessionToolbar>
+    <RunSkillButton />
   <SessionTimeline>
+    <SkillResultCard />
```

File-layout change:

```diff
 src/
 ├── commands/
+│   └── expand-skill.ts  # expands the slash command
 ├── sessions/
-└── transport.ts
+└── transport/
+    ├── client.ts
+    └── stream.ts
```

Call-tree or call-stack change:

```diff
 submitForm
   createSession
     persistPrompt
+    expandSkillMention
     launchAgent
-  navigateToSession
+  navigateToSession
+    subscribeToEvents
```

State or control-flow change:

```diff
 on(save)
-  write content
+  if content is unchanged
+    return cached result
+  write new content
+  invalidate cache
```

- **Whole code block** when most of it is new, omitted context would hide ownership or order, or the user needs a copyable target shape:

```ts
function expandSkill(command: string): string {
  const skillName = command.slice(1)
  return `use the ${skillName} skill`
}
```

## Mermaid diagrams

1. Keep boxes to 8 words or fewer. Put nouns in boxes and verbs on edges.
2. Keep each diagram to 12 nodes or fewer. Split larger graphs or collapse detail into a sub-process box.
3. Keep one shape per kind of thing (for example, rounded box for data, rectangle for step, diamond for decision) and one direction (`LR` or `TD`).
4. Quote labels that contain parentheses, quotes, or colons, such as `A["input (x)"]`.

Example:

```mermaid
sequenceDiagram
    participant Browser
    participant Server
    participant DB
    Browser->>Server: username + password
    Server->>DB: look up password hash
    DB-->>Server: password hash
    Server->>Server: compare hashes
    alt match
        Server-->>Browser: session token
    else no match
        Server-->>Browser: "wrong password"
    end
```

## Reading guide

Below a standalone diagram, add 2 to 4 short sentences explaining how to read it, including direction, shapes, and branch or error paths.
