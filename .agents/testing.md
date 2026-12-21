# Testing

Write an end-to-end test for every change a user can see or that reaches the disk.

Never delete or weaken a test to fit a change. Change an assertion only when the behaviour changed on purpose, and say so in the commit.

The full end-to-end suite is slow. While you work, run the tests for what you touched. Run the full suite once, at the end of a big change: a new feature, a change to shared code, or a large rebase.
