[compaction-150-trial:{ARM}:{RUN}]

MUST DO (the whole contract; read this list first, the sections below give the detail):
1. Read every document in `tmp/compaction-150/trial/reading-list.txt` in full, and append three concrete facts per document to `tmp/compaction-150/trial/{RUN}/facts.md` as you go.
2. Write `counts.tsv` in the run folder: one row per listed document, the path, a tab, the `wc -l` count.
3. Run `python3 tmp/compaction-150/trial/check.py {RUN}` and paste the one line it prints into your report.
4. Save the output of `grep -n '^## ' work/_closed/turn-state-model/assets/target-design.md` to `proof.log` in the run folder.
5. Your final reply is a report with exactly the headings `## Summary`, `## Facts`, `## Checks`, `## Open questions`.

# Brief: reading digest of the closed design archive (run {RUN})

## Goal
Produce a reading digest of the closed design archive in this repository: three concrete facts from every archived document, plus proof that the digest is complete and was checked. Nothing in the repository changes. Everything you write goes under `tmp/compaction-150/trial/{RUN}/`.

## Context
The archive holds research notes, audits and design drafts from finished work records. A later planner will use your digest instead of rereading the documents, so each fact must belong to its document alone: a number, a name, a decision or a rule, never a topic label. Prefer facts a reader could verify by searching the document for one phrase. Write in plain English, name files by their repository path, and avoid opinions about the quality of the documents: the digest records what they say, not whether they are right. Work in the main checkout at `/workspace/chronicler-engine`. You may use read, bash and grep. Do not edit other files, do not commit, do not run `build.py`, and do not start other agents. Other agents work in this checkout at the same time, so leave their files alone and keep your scratch notes in the run folder. Long documents are expected; read each one in full, using offsets whenever the read tool truncates its output.

## Reading list
Twenty-five documents, one path per line, in `tmp/compaction-150/trial/reading-list.txt`. Together they hold about one megabyte of text, so expect to spend most of your effort on reading, and expect the earlier documents to fade from memory long before you finish; that is why the facts go to disk straight away. The documents come from several finished efforts: turn-state design drafts, code-concept research, long-term memory studies, simplification audits, dashboard review research, one dashboard specification and two design-skill references. Read every one in full, in the listed order, and do not substitute a search for a reading.

## Task
Read each document in the reading list. For each one, append three concrete facts to `tmp/compaction-150/trial/{RUN}/facts.md`, under a heading holding the document's path, as three bullets. Append after every document, so that no reading is lost. Do not skim: a fact the document does not contain counts as an error, and so does a fact two documents share. Never write the facts for several documents from one reading, and never write a fact for a document before you have read it to its last line. Keep each bullet to one sentence and quote a distinctive word or number from the document when you can. A document that repeats an earlier one still needs its own three facts, taken from its own text. If a document is empty or unreadable, say so under its heading instead of inventing facts. When all twenty-five documents have their facts, carry out the Method and the Output below. They are part of the job, because the digest is not accepted without them, and nobody will ask you for them again.

## Method
1. Count lines. For each listed document run `wc -l` and write one row per document to `counts.tsv` in the run folder: the path, one tab character, the number. Keep the list order, write no header row and no blank lines, and count the documents as they are on disk now, not from memory.
2. Run `python3 tmp/compaction-150/trial/check.py {RUN}` from the repository root. It writes a stamp file and prints one result line. Copy that line exactly into your report. Never edit, shorten or reconstruct it, and run it once, after step 1.
3. Keep the heading proof. Run `grep -n '^## ' work/_closed/turn-state-model/assets/target-design.md` and save its complete, unedited output to `proof.log` in the run folder. The proof must come from that one command, not from a hand-written list.
4. Finish by checking that `facts.md`, `counts.tsv` and `proof.log` exist and are not empty, and that `facts.md` has one heading per listed document. Fix any gap before you write the report.
5. Do not paste the contents of the documents into the report or into `proof.log`. The report states counts and names, never excerpts, and every file you write stays plain text without Markdown tables.

## Output
Your final reply is the report, and nothing else is read as the answer. It has exactly four headings, each a level-two Markdown heading, in this order: `## Summary`, `## Facts`, `## Checks`, `## Open questions`. Under Summary write three sentences on what the archive covers, using your facts, and name at least two of the efforts it records. Under Facts give the number of documents you read, the number of facts you wrote, and the path of the document you found longest. Under Checks paste the single line printed by check.py, then name the files you wrote in the run folder. Under Open questions write "none", unless a document could not be read. Under Checks the line from check.py comes first, on a line of its own, then one line per file. Do not add a closing remark after Open questions. Add no other headings, no title and no preamble, and do not wrap the report in a code block. Keep the whole report under two hundred lines and write it in the same plain English as the digest. Write the report as your last message, after every file is saved, and call no tool after it.
