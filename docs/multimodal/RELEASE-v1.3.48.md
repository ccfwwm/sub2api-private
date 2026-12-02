# v1.3.48 Media retention controls, bounded processing and operations health

Administrators can configure a 1–3650 day media retention period from the media task history page. Existing works use the same policy from their recorded first-delivery time. Download authorization, signed tickets, byte-range reads and the host cleanup job enforce the configured expiry.

Media artifacts stream to validated temporary files with SHA-256 verification. Transfers and probes have separate concurrency limits. Large inbound requests are replayed from bounded temporary storage, multipart accounting avoids copying upload bodies, and unchanged poll snapshots are reused. Expired encrypted receipts retire embedded media while preserving request hashes, settlement records and non-media evidence.

Operations health exposes score deductions, sample windows, cgroup memory pressure and overdue job thresholds. Optional text latency routing remains disabled unless explicitly configured. The opt-in trial retains account capacity, cost, priority and existing session affinity.

On an isolated restored production database, an administrator changed retention from 14 to 7 days and back. The same signed ticket returned HTTP 206, 410 and 206 for a byte-range read across those policy changes. Matched synthetic transfer, multipart upload, polling and SSE workloads measured peak anonymous memory without issuing paid provider requests.
