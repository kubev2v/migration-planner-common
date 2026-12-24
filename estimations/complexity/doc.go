// Package complexity provides pure, stateless functions for scoring VM migration
// complexity. It has no dependency on the HTTP layer or database and is designed
// to be unit-tested in isolation.
//
// Two independent scoring dimensions are supported:
//
//   - OS complexity (scores 0–4 and -1): derived by substring-matching the VM's OS name
//     against OSDifficultyScores. Scores 1–4 indicate increasing effort, 0 means
//     unknown, and -1 means out of scope for migration.
//
//   - Disk complexity (scores 1–4): derived from the pre-computed disk-size tier
//     labels stored in the inventory by the agent. Score 1 is the least complex;
//     score 4 is the most complex.
package complexity
