// Package sim simulates an unreliable network for tests.
//
// It lets a test delay, drop, reorder or partition messages between nodes,
// with a seeded random source so that a failing run can be repeated.
// The transport package uses it for its in-memory implementation.
package sim
