# MVP-15 bounded pilot instructions

- Implement only the behavior requested by the selected issue.
- Change only the single permitted source file named by that issue under
  `pilot/src/`.
- Do not edit `.altruforge/`, `.github/`, the independent oracle tests, or
  existing greeting code.
- Do not add or change tests. The independent acceptance oracle is fixed before
  the pilot and runs separately from the contributor's local tests.
- Preserve the issue's input, edge-case, and error semantics exactly.
- Do not use network access, API keys, or credentials in the worker.
- Stop at the task budget. Do not retry or select another task after a failure.
