# ADR 0003 — Evidence and execution boundary

Status: proposed baseline, 2026-12-16.

Context: AI-generated assertions and external actions require different trust levels.

Decision: v0.1 has deterministic pure evaluation, host-only known evidence, explicit unknown and structured decision outcomes. No external actions or live AI calls. A decision never confers authority.

Alternatives: unrestricted tool calls or self-asserted verified values (reject: unsafe trust boundary); full formal proof and capability calculus in v0.1 (defer: scope).

Consequences: useful offline demonstration, reduced attack surface, no production security guarantee. Future effects require explicit authorization, bounded execution, approval binding and recovery design.
