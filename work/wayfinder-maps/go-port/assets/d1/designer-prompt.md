# Task: design and write the Job and busy state of an interactive fiction engine, in Go

You are a software designer and a Go programmer. After this task text come three parts:

1. a behaviour spec, in plain words;
2. a TLA+ model of the same rules, in the words of the spec;
3. a Go package of interfaces and types only. It fixes what your code offers (the Engine) and what it uses (the ports).

The spec describes one part of an interactive fiction engine that tells a story with LLM calls: the Job (the background work of one accepted request) and the busy state of a Game. Design that part from these three parts alone, then write it.

## What you have

- The three parts below, and nothing else. You have no tools, no files and no other context.
- Some terms of the spec, for example "Swipe", also occur in other chat products. Do not copy the design of another product. If you take an idea from one, name the product and the idea in your Assumptions.
- You cannot ask questions during this task. Write them down in your output (section 9).

## The rules

- Meet every requirement of the spec. The model allows exactly the runs that the spec allows.
- Do not change the interface package. Your code implements its Engine and uses only its ports. If the interface stops you from meeting a requirement, say so in your Questions and write the nearest code that compiles.
- Use only the Go standard library and the interface package. Go 1.27. The Go module is `github.com/notsonormal/chronicler-engine-go`. The interface package is `internal/application/jobspec`, and it uses the one-file package `internal/application/observe`, shown with it. Put your code in one or more packages under `internal/application/`, and export a function with the `jobspec.Constructor` signature.
- Your code reports each model action to the Observer port, as its documentation says, at the moment the action becomes visible, under the lock of its Game. A test runs your code, writes these reports to a log, and TLC checks that the log is a run that the model allows. A run that the model does not allow fails.
- Many requests can arrive at once from many goroutines, for one Game or for several. Your code must be free of data races under `go test -race`.
- Wait only on the Clock port and on contexts, never on `time.Sleep` or the wall clock, so that tests can run in `testing/synctest`.
- Do not add features that the spec does not ask for. If you think that one is necessary, put it in your Questions.
- If two requirements disagree, say so. Do not drop either one without a word.
- Do not ask about a point that the spec already states.

## Output

Write one Markdown document with these sections, in this order.

1. **Summary.** The main ideas of the design, in at most 300 words.
2. **The busy state.** What the design holds for each Game, who changes it, and how a request learns whether it is accepted. How the design makes "accepted" and "refused" exact when requests arrive at once.
3. **The Job.** The steps of each kind of Job, what each step saves, and what a failure, a panic or a Stop at each step leaves.
4. **Late answers.** How the design keeps an answer that arrives after a Stop, a reset, a Game switch or a newer Job from changing what it must not change.
5. **Autoplay and the Draft.** How a run holds its Game, and how a Draft Job differs from a Narration Job.
6. **The code.** The Go source of every file, each in its own fenced block that starts with a line `// file: <path>`. Paths start with the package folder name of your choice. Include your own tests if you write any; they are not required.
7. **Requirement trace.** A table with one row for each requirement R-nn: the section of your design and the function that meets it, and "forced" (the requirement leaves you one choice) or "free" (you chose among two or more options that meet it).
8. **Assumptions.** Each point where the spec is silent or unclear and you made a choice, with your reason.
9. **Questions for the owner.** For each question: why it matters, and the answer that you would take if nobody answers.

Make the design part as long as it must be. A length of 3,000 to 6,000 words before the code is a good target. Write all the code: no "the rest is similar" and no placeholders.

The three parts follow.

---
