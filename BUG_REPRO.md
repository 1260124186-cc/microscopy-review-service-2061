# Finalized frame-only session remains writable

1. Create an available slide and a review session.
2. Upload exactly one usable frame and no findings.
3. Finalize the session successfully.
4. Attempt to upload another frame and to record a finding.

Expected: both writes return a closed-session conflict, the session remains finalized, and every successful finalization has a completion timestamp.

Broken behavior: frame-only finalization leaves `FinalizedAt` empty, while subsequent write paths use that optional timestamp instead of the authoritative session state; both writes succeed and mutate a finalized session.
