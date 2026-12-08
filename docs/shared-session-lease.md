# RND-06.6 — shared session lease prototype

Linux flock on one stable inode plus a synced atomic intent record. A lease
owner must hold the descriptor throughout live session ownership, including
probes and transitions. Missing, corrupt, starting, active or stopping state
blocks a new reservation until external reconciliation confirms release.
Lock release after process death is not proof of provider release.
Use one protected local filesystem directory shared by cooperating containers;
do not use the existing world-writable helper-data directory unchanged.
Do not remove or replace the lock file. The API assumes serialized use by
one owner; Write is a low-level trusted operation, not an untrusted API.
No real RouterOS lease bridge, process supervisor, remote release check or
startup reconciliation is implemented. Unified Runtime is not wired to this
prototype yet. Legacy Xray and Helper do not participate in this lock.
Do not deploy or claim system-wide enforcement until those gates pass.
Test coverage includes exclusive acquisition and persistence across reopen;
a separate-process and actual RouterOS mount test are still required.
