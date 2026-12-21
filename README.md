# Altruforge MVP-15 quality pilot

Isolated Linux/amd64 acceptance fixture for bounded Altruforge E2E testing.

The proposed MVP-15 pilot contains three independent code tasks under
`pilot/src/`. Its pre-authored acceptance oracles are under
`.altruforge/pilot/oracles/`; the project policy denies the agent write access
to those tests and to the project configuration.

The project manifest is deliberately disabled while the fixture is reviewed.
No task run, model turn, or Draft PR is authorized until the maintainer enables
the project and approves the frozen task set and budgets.
