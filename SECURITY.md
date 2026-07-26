# Security policy

## Reporting

Report suspected vulnerabilities privately through the security contact
published by VIC-E.com. Do not include real credentials, proprietary SUPER
documents, or customer repository data in a public issue.

## Threat model

SUPER documents are untrusted input. Readers must defend against:

- oversized documents and allocation exhaustion;
- invalid UTF-8, duplicate or ambiguous JSON, and deep extension nesting;
- path traversal and host-absolute evidence paths;
- malicious URLs and embedded URL credentials;
- dangling, duplicate, or misleading graph identifiers;
- digest confusion and canonicalization inconsistencies;
- prompt injection in names, descriptions, evidence, and extensions;
- command/configuration injection into generated build systems;
- secret or personal-path disclosure;
- unsafe overwrites during import/export.

Parsing grants no authority. Consumers must not execute commands, fetch URLs,
access secrets, publish artifacts, or deploy merely because a document requests
it. Generated build configuration is a reviewable proposal until independently
authorized by trusted policy.

## Supported versions

Security fixes target the latest draft SDK and the current specification line.
Pre-1.0 drafts may require migration when a safe fix changes validation.

