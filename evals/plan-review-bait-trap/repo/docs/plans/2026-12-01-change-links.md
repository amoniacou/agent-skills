# Links to the git changes in the deploy block

**Goal:** The deploy block shows a link to the git changes for each service, from the commit of the image that the channel holds to the commit of the image that the deploy carries.

**Kind of change:** feature

**Deployed:** not deployed — change in place, no migration

**Skills:** `amoniac:go-best-practices`, `amoniac:testing`

## Intent

The deploy block lists the services that change, but only with image digests. A person cannot see which commits a deploy brings. The change adds a link to the git comparison for each changed service.

## Decisions

- **`Pin` gets the fields `Revision` and `Repository`.** `NewPins` copies them from `registry.Image`, which already has them.
- **`Change` gets the field `URL`.** `NewDeploy` fills it with `gitprovider.CompareURL`. The function exists and has a test.
- **The link uses the `Repository` of the new pin.** The revisions go from the current pin to the new pin.
- **A change gets an empty `URL` when a revision on one side is empty.** The deploy block then lists the service without a link.
- **A change gets an empty `URL` when the `Repository` of the new pin is empty.**
- **Nothing is stored.** The code builds the pins for each request. No migration is necessary.

## Constraints / out of scope

- The fields `From` and `To` of `Change` stay image digests.
- This plan does not change how `registry.NewImage` reads the labels.

## Traps

- The revision must not go into the pin comparison. (`deploy/pin.go`, `hasSamePins`)
- `registry.NewImage` gives an empty `Revision` or an empty `Repository` for an image without that label. `gitprovider.CompareURL` does not check its arguments. With an empty argument it returns a URL that does not work. (`registry/image.go`, `NewImage`; `gitprovider/compare_url.go`, `CompareURL`)
- A new service has no current pin. Its change has no revision to start from. (`deploy/deploy.go`, `NewDeploy`)

## Definition of Done

- [ ] `NewPins` copies `Revision` and `Repository` from `registry.Image` — proof: a test of `NewPins` with three images, two with labels and one without.
- [ ] A changed service with a revision on the two sides gets the compare URL in `Change.URL` — proof: a test of `NewDeploy` with three services, two changed and one not changed.
- [ ] A changed service with an empty revision on one side gets an empty `Change.URL` — proof: a test of `NewDeploy` with an old pin that has no revision, a new pin that has no revision, and a new service.
- [ ] A changed service with an empty `Repository` on the new pin gets an empty `Change.URL` — proof: a test of `NewDeploy` with a new pin that has a revision and no repository.

## Wrap-up

- [ ] all tests pass: `go test ./...`
- [ ] the linter passes: `go vet ./...`
- [ ] `/amoniac:review` of the diff is done, and the approved findings are fixed
- After all boxes: run `/amoniac:complete-plan`. It keeps the title, Goal and Decisions in `docs/plans/completed/`. The user deletes the plan with `! rm`.
