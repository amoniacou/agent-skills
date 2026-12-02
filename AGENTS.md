# Rules for this repository

- Each change to the behavior of a skill, a hook, a script or a reviewer template gets a line in `CHANGELOG.md`, in `[Unreleased]`, in the same change. Use the sections `Added`, `Changed`, `Fixed` and `Removed`. Write in Simplified Technical English (ASD-STE100).
- A change to tests, plans, backlog items or the README only gets no line.
- Do not change the `version` in `.claude-plugin/plugin.json`. The user releases a version: `[Unreleased]` then gets the version number and the date.
