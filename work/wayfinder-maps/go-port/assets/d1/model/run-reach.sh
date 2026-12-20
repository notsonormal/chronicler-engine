#!/bin/bash
# Reachability checks: each target must make TLC report a violation (a trace to the named state).
# usage: model/run-reach.sh [target ...]   (needs TLC_CMD, see README.md; no target means all)
cd "$(dirname "$0")"
mkdir -p reach
# target:base:kind   (kind INVARIANT, or PROPERTY for an action property)
for spec in \
    NR_TwoJobsLive:reach:INVARIANT NR_FailureWhileTail:reach:INVARIANT NR_ActionGivenBack:reach:INVARIANT \
    NR_LateAnswerPending:reach:INVARIANT NR_RunCompletes:reach:INVARIANT NR_RunEndsOnFailure:reach:INVARIANT \
    NR_DraftUsed:reach:INVARIANT NR_EventMessage:reach:INVARIANT NR_SecondSwipe:reach:INVARIANT \
    NR_OptionsOffered:reach:INVARIANT NR_OptionsFailed:reach:INVARIANT NR_StaleRefused:reach:INVARIANT \
    NR_StaleAfterReset:reach:INVARIANT NR_GameGone:reach:INVARIANT NR_LateSetDropped:reach:PROPERTY \
    NR_LineLost:reach:INVARIANT NR_EventQuantified:reach:INVARIANT NR_OptionsAfterFailure:reach:INVARIANT \
    NR_OptionsMissing:reach:INVARIANT NR_EarlierChatBack:reach:PROPERTY NR_UseOnInput:reach-use:PROPERTY \
    NR_ImpersonateWritesAhead:reach-wa:INVARIANT NR_UseWritesAhead:reach-wa:INVARIANT \
    NR_StoryMemoryDegraded:reach-wa:INVARIANT NR_OpeningRetryFires:reach:PROPERTY \
    NR_OptionsCallActionBack:reach:PROPERTY NR_OpeningUseFires:reach-use:PROPERTY \
    NR_TailPanicAfterAccept:reach-wa:PROPERTY NR_PanicAfterSave:reach-wa:PROPERTY \
    NR_UseOnInputWritesAhead:reach-use:PROPERTY NR_RequestOverDraft:reach:PROPERTY NR_StopFailsOnIdle:reach:INVARIANT ; do
  IFS=: read -r t base kind <<< "$spec"
  if [ $# -gt 0 ] && [[ " $* " != *" $t "* ]]; then continue; fi
  sed "s/^CHECK_DEADLOCK FALSE\$/CHECK_DEADLOCK FALSE\n$kind $t/" $base.base > reach/$t.cfg
  echo "== $t"
  $TLC_CMD reach/$t > reach/$t.out 2>&1
  grep -m1 -E 'Invariant .* is violated|Temporal properties were violated|Action property .* is violated|No error has been found' reach/$t.out
done
