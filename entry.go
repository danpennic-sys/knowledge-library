// Copyright (c) 2026 Operator Pages LLC
// SPDX-License-Identifier: MIT

package main

import "time"

// Entry matches ENTRY_SCHEMA.md under KL-MVP-001 Rev 0.1.
// No signatures. No hash chain.
type Entry struct {
	ID                 string            `json:"id"`
	Content            string            `json:"content"`
	Status             string            `json:"status"`
	SubmittedAt        time.Time         `json:"submitted_at"`
	SubmittedBy        string            `json:"submitted_by"`
	VerificationBlock  *VerificationBlock `json:"verification_block,omitempty"`
	History            []HistoryItem     `json:"history"`
}

type VerificationBlock struct {
	What     string    `json:"what"`
	Who      string    `json:"who"`
	Evidence string    `json:"evidence"`
	When     time.Time `json:"when"`
	Limits   string    `json:"limits"`
}

type HistoryItem struct {
	At     time.Time `json:"at"`
	Status string    `json:"status"`
	Note   string    `json:"note,omitempty"`
}

const (
	StatusUnverified  = "Unverified"
	StatusUnderReview = "Under Review"
	StatusVerified    = "Verified"
	StatusDisputed    = "Disputed"
	StatusWithdrawn   = "Withdrawn"
)

func validStatus(s string) bool {
	switch s {
	case StatusUnverified, StatusUnderReview, StatusVerified, StatusDisputed, StatusWithdrawn:
		return true
	default:
		return false
	}
}

func (v *VerificationBlock) complete() bool {
	return v != nil && v.What != "" && v.Who != "" && v.Evidence != "" && !v.When.IsZero() && v.Limits != ""
}
