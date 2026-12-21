# Testing

Every change a user can see, or that reaches the disk, gets an end-to-end test. Never delete or weaken an existing test to fit a change; change an assertion only when the behaviour changed on purpose, and say so in the commit.

The full end-to-end suite is slow. While working, run the checks and tests for what you touched. Run the full suite once, at the end of a significant change: a new feature, shared code, or a large rebase.
