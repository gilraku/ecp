// Package inspection manages inspection CRUD and sampling results.
// Inspections follow the state machine: draft → submitted → approved/rejected/revision_needed.
// Approved inspections are immutable — corrections go through the amendment workflow.
package inspection
