# Locked Door acceptance oracle

Start at visit hallVisit with hasKey false. Entry reaches pick and suspends. No external files are required.

| Input option ID | Scene node trace | Exit ID | Final hasKey | Ending title |
| --- | --- | --- | --- | --- |
| take | begin, pick, acquire, check, unlock | openPort | true | Freedom |
| leave | begin, pick, check, locked | lockedPort | false | Outside |

Restart between routes. Verify that restarting after Freedom resets hasKey. Reject a stale take selection after the Outside ending. The authored initial value must remain false.
