# Copilot prompts

Start each task with the following prompt, replacing the task number:

> Read .github/copilot-instructions.md, docs/roadmap.md, docs/architecture.md and the active task document. Inspect the repository. Guide me through the task one small step at a time. Explain what I should write and why. Do not modify files unless I explicitly ask. Wait for me to complete each step.

## Task 006 — Testing, CI/CD, and Repository Security
> Read .github/copilot-instructions.md, docs/roadmap.md, docs/architecture.md and docs/tasks/006-testing-ci.md. Inspect the repository and guide me through Task 006 one small step at a time. Do not modify files unless I explicitly ask, and do not proceed to the next step until I confirm. Keep crash-log contents local; use only synthetic secrets in secret-detection tests. Do not proceed to Task 007 without my approval.

## Review
> Review my current changes against the active task. Explain bugs, edge cases and design tradeoffs. Do not edit my files.

## Validate
> Run the applicable acceptance checks for the active task. Report commands, actual results and remaining gaps. Do not mark the task complete unless its criteria are satisfied.

## Implement (optional)
> Implement only the explicitly requested step, including focused tests. Explain the changes and run applicable checks. Do not commit or push.
