# Review checklist

Comment and doc cleanup in the files that the change touches is expected. It is neither scope creep nor churn.

## Spec

Check the diff against every requirement of the spec: the issue, the ticket or the PRD. Report:

- (a) requirements that the spec asks for and the diff leaves missing or partial.
- (b) behaviour in the diff that the spec did not ask for (scope creep).
- (c) requirements that look implemented, where the implementation looks wrong.

Quote the spec line for each finding.

## Standards

Check the diff against each documented standard and the smell baseline below. Report:

- (a) each place where the diff breaks a documented standard. Cite the file and the rule.
- (b) each baseline smell. Name it and quote the hunk.
- (c) each defect: behaviour that is wrong, whether or not a spec or a standard names it. Give the file:line and why it is wrong.

Keep hard violations of documented standards apart from judgement calls. Skip anything that tooling enforces.

### Smell baseline

The smell baseline is a fixed set of Fowler code smells (_Refactoring_, chapter 3). Two rules bind it:

- **The repo overrides.** A documented repo standard always wins. Where it endorses something that the baseline would flag, suppress the smell.
- **Always a judgement call.** Label each smell as a heuristic ("possible Feature Envy"), never as a hard violation.

Match each smell against the diff:

- **Mysterious Name.** The name of a function, variable or type does not say what it does or holds. Fix: rename it. If no accurate name exists, the design is unclear.
- **Duplicated Code.** The same logic shape is in more than one hunk or file of the change. Fix: extract the shared shape and call it from both places.
- **Feature Envy.** A method uses the data of another object more than its own. Fix: move the method onto the data it envies.
- **Data Clumps.** The same few fields or parameters always travel together, so they form a missing type. Fix: bundle them into one type and pass that type.
- **Primitive Obsession.** A primitive or a string stands in for a domain concept that deserves its own type. Fix: give the concept its own small type.
- **Repeated Switches.** The same `switch` or `if` cascade on the same type comes back across the change. Fix: replace it with polymorphism, or with one map that both sites share.
- **Shotgun Surgery.** One logical change forces scattered edits across many files of the diff. Fix: gather what changes together into one module.
- **Divergent Change.** The change edits one file or module for several unrelated reasons. Fix: split it so that each module changes for one reason.
- **Speculative Generality.** An abstraction, parameter or hook serves a need that the spec does not have. Fix: delete it. Inline the code until a real need exists.
- **Message Chains.** The caller depends on a long navigation such as `a.b().c().d()`. Fix: hide the walk behind one method on the first object.
- **Middle Man.** A class or function mostly passes calls on to another. Fix: remove it and call the real target directly.
- **Refused Bequest.** A subclass or implementer ignores or overrides most of what it inherits. Fix: drop the inheritance and use composition.
