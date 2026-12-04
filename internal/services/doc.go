// Package services holds the probing loop and rollups.
//
// The prober is a single goroutine inside the API process: one ticker,
// per-monitor due schedules, consecutive-failure/success counting for
// incident open/close, and a daily prune that folds old checks into
// day_rollup. See ADR 0001.
package services
