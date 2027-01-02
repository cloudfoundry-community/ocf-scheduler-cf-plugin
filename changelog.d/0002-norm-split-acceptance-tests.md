[Chores]
- The pipeline's test job runs the tests that need no Cloud Foundry, with `make unit-tests`.
- The acceptance tests have their own pipeline, `ci/acceptance.yml`, started by hand.
