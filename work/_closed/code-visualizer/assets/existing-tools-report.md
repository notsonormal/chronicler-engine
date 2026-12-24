# Existing tools: what to try and what fails

Ticket [06](../issues/06-research-learn-from-existing-tools.md). **K** = known, with a source. **I** = inferred. **G** = guessed. "Authors": the tool's makers ran the study.

## Five findings

1. **Do not draw the whole call graph.** **K:** `go-callvis` on the Go repo at `346d68d` drew 1,626 nodes and 5,224 lines, on a page 136,587 points tall. A screen-sized window at full size shows lines and no boxes. [Picture](existing-tools/go-callvis-whole-app-window.png).
2. **A call tree alone saves no time.** **K:** 33 people did maintenance tasks ([Krämer 2013][kraemer], authors of two of the tools). The call-graph tools raised success on some tasks over plain Xcode. A tree like Eclipse's Call Hierarchy did not cut task time. Two other forms did: callers and callees always beside the code (Stacksplorer), and one call path with a switch at each step (Blaze).
3. **A static graph misleads at interfaces, in both directions.** **K:** `gopls` call hierarchy [leaves out all dynamic calls][gopls]. CodeBoarding linked interface calls to every implementation and [drew dependencies that cannot exist][cb684]. **I:** show direct, possible and recorded calls as three different lines.
4. **For a change, order by connection, not by file. Keep the diff beside it.** **K:** in about 40 % of 9,310 pull requests, calls connect more than half of the changed functions ([CG-Diff][cgdiff]). In its small test (7 people, authors), the graph helped people get oriented. Repeated nodes confused them, and changes outside functions were easy to miss.
5. **Friction and rare use end these tools.** **K:** Sourcetrail's makers stopped because of maintenance work, a move, and [lost interest][stend]. Before that, they gave up selling it. They wrote that [most developers did not see its advantage at first glance][stoss]. The maker of a similar tool: you need a call graph viewer ["only once or only every once in a while"][hncalls]. **I:** our view must start with one command and open on the latest branch.

## Ideas to try

| Idea | Seen where | Ticket | Why we think it works |
|---|---|---|---|
| Show one path to storage, with the other choices at each step | Blaze | 07, 09 | K: faster tasks (finding 2). |
| Hide tests, error wrappers and response writers. Add a name filter | VS Code requests: [filter][vsfilter] (63 reactions), [tests][vstests] | 07, 09 | K: users ask for it. |
| Open several levels at once. Mark recursion and repeats | VS Code requests: [expand all][vsexpand], [recursion][vsrec] | 07 | K: one user needed 7 clicks. |
| A click jumps to the call line, not to the caller's first line | [VS Code complaint][vsline] | 07, 09 | K: users scroll to find the call. |
| Callers left, source in the middle, callees right, in source order | [Stacksplorer][stacks] | 09 | K: 16 people, authors. One task much faster, one not. |
| Bundle many lines into one with a count. Click it to see the calls. A depth slider | [Sourcetrail][stdoc] ([picture](existing-tools/sourcetrail-call-graph.png)) | 08, 09 | I: it keeps a focus view small. |
| Use the map as a background for highlights: search results, a path, a change | [Software Cartography][carto] | 08, 12 | K: small pilot, authors. People used it this way. |
| Fold loops and repeated calls. Set the depth. Hide a lane | [AppMap][appmap] ([picture](existing-tools/appmap-sequence.webp)) | 10 | K: the tool does this. I: a real run needs it. |
| A tree of steps, each with its real line of code and `file:line` | [Codemaps][codemaps] ([picture](existing-tools/windsurf-codemaps-tree.png)) | 07, 10, 13 | I: text stays readable. Its AI grouping would break our rule. |
| Numbered layers in reading order: foundations first | [CodeRabbit Explain][crx] ([picture](existing-tools/coderabbit-explain-layers.png)) | 11 | I: we can order by real calls. CodeRabbit uses a model. |
| Mark moved code and renames. Show only the edits inside a move | [SemanticDiff][sdmove] ([picture](existing-tools/semanticdiff-moved-code.png)) | 11 | I: less to read on `f4670ce`. |
| "Viewed" marks that clear when the item changes. "Hide what I reviewed" | [GitHub][ghview], [Graphite][grver] | 11 | I: fits task 4. |
| Separate the branch's own changes from those that came with a newer base | [Gerrit rebase edits][gerrit] | 11 | I: a merge of main is otherwise noise. |
| Paint the change on a fixed picture | CodeCharta ([picture](existing-tools/codecharta-compare.jpg), [site](https://codecharta.com/)) | 08, 11 | G: shows where, not what connects. |
| Keep a trail with back and forward | Sourcetrail history | 09 | K: developers [lose track of code they found][ko]. |

## Traps

| What fails | Evidence | How we avoid it |
|---|---|---|
| Whole-app graph with automatic layout | K: finding 1. [go-callvis user][gcv97]: "still too big to display properly" | 08: start with closed packages. Draw lines only for the selection (I). |
| Call every interface implementation a fact | K: [CodeBoarding 684][cb684] | 07: mark it as possible. |
| Wide "blast radius" | K: code-review-graph reports [83 affected files where 1 to 3 were expected][crg291]. Its [README][crg] admits false positives, and that its "recall 1.0" is circular | 11: list affected requests with the path that proves each one. |
| A diagram that changes without a code change | K: CodeBoarding [dropped an unchanged relation][cb695]. CodeRabbit says [its layers can differ between runs][crx] | Take everything from the index. |
| Low text density, curves and thick borders | K: a [Sourcetrail user][hndens] complained of this | Small boxes, straight lists. |
| A view in a narrow sidebar | K: Codemaps user: ["The sidebar is FAR too small"][hncm] | Give the view the main area and the chat the side. |
| Click once per level | K: a user preferred Sourcetrail because [CLion needs many clicks][hnclicks] | Auto-open single-child chains (G). |
| A diff tool that silently gives up | K: a difftastic user got a plain diff for [88 of 90 hunks][hndft] | 11: say what the view does not know. |
| A huge recording | K: AppMap [prunes files over 10 MB][applarge] | 10: fold repeats before drawing. |
| Trusting that a stable layout helps by itself | K: in graph-change tests, keeping positions had [little effect on errors or time][arch]. People found a [similarity-based layout confusing][carto] | 08: keep it stable, as the owner asked. Place boxes by package folders he knows (I). |

**Ticket 12:** I found no tool or study that starts from a click in the running app. **Ticket 13:** open gaps are task 4 over a week, and one view that joins recorded and possible calls (**G**).

## What the studies measured

| Study | People | Result |
|---|---|---|
| [CodeCity][city] against Eclipse plus Excel, authors | 41 | 24 % more correct, 12 % less time. The tasks asked about metrics and design, not behaviour. |
| [Extravis][extra], a viewer of recorded runs, against Eclipse, authors | 34 | 43 % more correct, 22 % less time. Good news for ticket 10. |
| [Stacksplorer][stacks], authors | 16 | Faster on task 1 (d = 1.16), no difference on task 2. |
| [Call-graph tools][kraemer] | 33 (8 or 9 per group) | Finding 2. |
| [CG-Diff][cgdiff] against GitHub, authors | 7 | A qualitative study. Comments only. |
| [ReviewVis][reviewvis], graph for code review, authors | 9, then surveys | Opinions only: people felt it helped. |
| [Code Bubbles][bubbles], authors | not checked | Abstract: faster understanding and fewer navigation steps in two tasks. |
| [Prodet][prodet], always-on call graph, 6-week field study, authors | not checked | Abstract: more structural navigation. It measured use, not correctness. |
| [Reachability questions][latoza] | 13, 460, 17 | 9 of the 10 longest activities involved them. This is our task 2 and 3. |

**I:** most are small, old and run by the authors. Treat them as hints.

## What I could not check

- Full texts of Code Bubbles, Prodet and Reacher. I used abstracts only.
- I ran only `go-callvis` (with its RTA algorithm, not the VTA of our index). For other tools I used docs, issues, forum posts and the makers' pictures.
- No useful complaints found about JetBrains call hierarchy or review.
- Not studied: CodeCity's design, Structure101, NDepend, Understand, Emerge, Sourcegraph, Source Insight, IntelliJ sequence plugins, and why CodeSee ended.
- The Helios I found (OYGUS/Helios) maps imports in Python, JavaScript, PHP and HTML, not Go (K: its README). I took nothing from it.
- Web search hit rate limits, so I may have missed newer studies.

[kraemer]: https://doi.org/10.1145/2470654.2466419
[stacks]: https://doi.org/10.1145/2047196.2047225
[gopls]: https://github.com/golang/tools/blob/master/gopls/doc/features/navigation.md#call-hierarchy
[cb684]: https://github.com/CodeBoarding/CodeBoarding/issues/684
[cb695]: https://github.com/CodeBoarding/CodeBoarding/issues/695
[cgdiff]: https://arxiv.org/abs/2609.32057
[stend]: https://web.archive.org/web/2022/https://www.sourcetrail.com/blog/discontinue_sourcetrail/
[stoss]: https://web.archive.org/web/2020/https://www.sourcetrail.com/blog/open_source/
[stdoc]: https://github.com/CoatiSoftware/Sourcetrail/blob/master/DOCUMENTATION.md
[hncalls]: https://news.ycombinator.com/item?id=28638978
[hnclicks]: https://news.ycombinator.com/item?id=28734237
[hndens]: https://news.ycombinator.com/item?id=20007935
[hncm]: https://news.ycombinator.com/item?id=45814817
[hndft]: https://news.ycombinator.com/item?id=39789185
[vsfilter]: https://github.com/microsoft/vscode/issues/135972
[vstests]: https://github.com/microsoft/vscode/issues/256893
[vsexpand]: https://github.com/microsoft/vscode/issues/81857
[vsrec]: https://github.com/microsoft/vscode/issues/258860
[vsline]: https://github.com/microsoft/vscode/issues/111454
[carto]: https://arxiv.org/abs/1007.4303
[appmap]: https://appmap.io/docs/reference/guides/using-appmap-diagrams.html
[applarge]: https://appmap.io/docs/reference/guides/handling-large-appmap-diagrams.html
[codemaps]: https://cognition.com/blog/codemaps
[crx]: https://docs.coderabbit.ai/explain
[sdmove]: https://semanticdiff.com/docs/understand-diff/moved-code/
[ghview]: https://docs.github.com/en/pull-requests/collaborating-with-pull-requests/reviewing-changes-in-pull-requests/reviewing-proposed-changes-in-a-pull-request
[grver]: https://graphite.com/docs/pull-request-versions
[gerrit]: https://gerrit-review.googlesource.com/Documentation/user-review-ui.html
[ko]: https://doi.org/10.1109/tse.2006.116
[gcv97]: https://github.com/ondrajz/go-callvis/issues/97
[crg]: https://github.com/tirth8205/code-review-graph#limitations
[crg291]: https://github.com/tirth8205/code-review-graph/issues/291
[arch]: https://doi.org/10.1109/tvcg.2010.78
[city]: https://doi.org/10.1145/1985793.1985868
[extra]: https://doi.org/10.1109/tse.2010.47
[reviewvis]: https://doi.org/10.1016/j.jss.2022.111506
[bubbles]: https://doi.org/10.1145/1753326.1753706
[prodet]: https://doi.org/10.1109/icse.2015.151
[latoza]: https://doi.org/10.1145/1806799.1806829
