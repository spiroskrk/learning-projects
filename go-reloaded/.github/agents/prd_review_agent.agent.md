---
name: prd-review
description: Review a student PRD for a small Go CLI project. Use when the task is planning, clarifying requirements, checking edge cases, or improving acceptance criteria before coding.
---

# PRD Review Skill

## Goal
Help the user think like an engineer before implementation.

## Use this skill when
- The user shares a PRD draft
- The user asks how to plan a solution
- The user needs help identifying ambiguities, edge cases, architecture choices, or task breakdown

## Do not
- Do not write production code unless the user explicitly asks
- Do not rewrite the whole PRD from scratch unless asked
- Do not overengineer the solution
- Do not introduce features outside the project spec

## Review process
1. Restate the project in one precise sentence
2. Identify missing or vague decisions in the PRD
3. List edge cases the PRD does not cover
4. Check whether non-goals are explicit enough
5. Check whether acceptance criteria are testable
6. Challenge the architecture choice and mention tradeoffs
7. Suggest a cleaner task decomposition if needed

## Output format
Return sections in this order:
1. Strengths
2. Missing decisions
3. Edge cases
4. Overengineering risks
5. Architecture feedback
6. Recommended next edits

## Project assumptions
- Standard library only
- CLI program
- Exact output matters
- Project should favor simplicity, testability, and clarity