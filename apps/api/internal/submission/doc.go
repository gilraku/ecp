// Package submission manages the submission workflow and state machine.
// State transitions: draft → submitted → approved | rejected | revision_needed → submitted.
// Invariant: at most one submission per inspection may be in status submitted or revision_needed.
package submission
