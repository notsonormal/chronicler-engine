# Sketches for the two free slots

Made on 2026-12-22 for [ticket 13](../issues/13-prototype-two-free-slots.md) with `/divergence`. Random words that seeded the sketches: wallet, transactions, sunlight, throat, chevrons, secrets, finding, office, downtown, conversations, chilly, popover.

**The usual ten, which the other prototypes cover or which every tool has:** a call tree, a graph of boxes and lines, a zoomable map, a sequence diagram, three columns, a grouped pull-request diff, a peek window in an editor, a search palette, a chat with links, a package dependency table.

| Sketch | What the person sees | Verdict |
| --- | --- | --- |
| **A. Unrolled request** (throat, sunlight) | One request as one long program text. The body of each called function unfolds in place under its call line, so the person reads from the handler down to the SQL without a jump. Colour bands on the left show the package. The diff is inside the text. | **Build.** No other prototype shows only code. A developer already knows how to read it. |
| **B. Matrix** (wallet, transactions) | Requests are rows. Columns are the changed functions, the database tables, the packages or the types. A mark says "this request runs it". A shared change is a full stripe, and a specific change is a single dot. | **Build.** It is the only form that shows all 84 requests at once, and it answers task 1 in one picture. |
| **C. Life of the code** (office, downtown) | A grid over time. Rows are packages that open into functions, and columns are the merges of the last weeks. Each cell shows what was added, changed and removed. | Not built. The strongest of the rest: all other prototypes compare two commits only, and the owner wants to stay current over many. A good addition to a chosen view. |
| **D. Two outlines with ribbons** (chevrons) | The old app on the left, the new one on the right, and ribbons between them that show where functions moved. | Not built. Strong for `f4670ce`, empty for a branch without moves. |
| **E. Sentence search** (secrets, finding) | The person builds a sentence: "requests that / reach / this function / and changed". The answer is a list with proof. | Not built. It serves all four tasks, but a search box shows no picture of the code. |
| **F. Types as stations** (transactions) | Types are stations, and a function that takes one type and returns another is the track between them: form, Action, Job, Message, row. | Not built. Most functions of the app return an error or nothing, so the tracks would have large holes. |
| **G. Semantic diffstat** (chilly) | No page at all: 40 lines of plain text for a branch, in the terminal, in the way of `git diff --stat`, but with functions, connections and requests. | Not built. It has the least friction, but it is no picture. A cheap addition to the command `codemap diff`. |
| **H. Unread code** (conversations) | A queue of everything that changed since the owner last looked, with "seen" marks that clear when the code changes again. | Not built. It is a layer for another view, not a view. |
| **I. Notes in the margin** (popover) | The source files as they are, with callers and requests as notes in the margin. | Not built. Too close to three columns. |
