# ADR-0001: Record architecture decisions

- Status: Accepted
- Date: 2026-12-04

## Context
Project sheet rule A4 says conflicting priorities must be resolved and the decision written down. Decisions made only in someone's head are forgotten, and new contributors cannot tell *why* things are the way they are.

## Decision
We use Architecture Decision Records (ADRs) in the lightweight format proposed by Michael Nygard: Context, Decision, Consequences. One file per decision in `docs/adr/`, numbered, never deleted. A changed decision gets a new ADR that supersedes the old one.

## Consequences
A small writing cost per decision, in exchange for a searchable history. The project sheet's decision log (A14, D-01..D-08) is the starting point; those entries will be migrated as ADRs when they are next touched.
