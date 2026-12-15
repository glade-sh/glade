# Account feed User mentions

The project-owned `mentions.apex` probe ran as anonymous Apex in a Chatter-enabled Salesforce scratch org on 2026-11-29. `org.jsonl` retains the 18 sanitized observations at API 50.0 and the 18 at API 68.0. Both endpoints returned the same observations.

The probe covers omitted and explicit feed item kind, a mention-only message, literal @ text, an Account ID in a mention, and an absent User ID. It reads each successful post through SOQL, the direct ConnectApi read, and the parent record feed. The probe rolls back its fixtures.
