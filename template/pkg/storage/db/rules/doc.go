// Package rules holds tests, and only tests, for the business rules the
// database enforces: the [DB] rules in support/rules/. Each test file matches
// a rules file (statuses_test.go for statuses.md, ...), and runs against a
// fresh database built by dbtest. Run them with `task test`.
package rules
