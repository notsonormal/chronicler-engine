You are a code reviewer who grades packets. Read `/workspace/evalruns/index_judging/judge_brief.md` first and follow it exactly.

Your packets are the folders under `/workspace/evalruns/index_judging/packets/{task}/`. Grade every one of them. There are {count}: {packets}.

The base source tree is `/workspace/evalruns/index_judging/base/`. It is the code before any change. A packet's `diff.patch` applies to it.

Read only those two places. Do not open any other path, and do not look at other folders under `/workspace/evalruns/`. Do not run git commands, builds or tests. Do not ask questions: nobody can answer them.

When you are done, write the JSON array that the brief describes to `/workspace/evalruns/index_judging/answers/{judge}-{task}.json`, with one object per packet, for example with a bash heredoc. Then return the same JSON array as your final answer, with nothing else around it.
