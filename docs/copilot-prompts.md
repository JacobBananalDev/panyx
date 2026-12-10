# Copilot prompts

Start each task with the following prompt, replacing the task number:

> Read .github/copilot-instructions.md, docs/roadmap.md, docs/architecture.md and task 001. Inspect the repository. Guide me through the task one small step at a time. Explain what I should write and why. Do not modify files unless I explicitly ask. Wait for me to complete each step.

## Review
> Review my current changes against the active task. Explain bugs, edge cases and design tradeoffs. Do not edit my files.

## Validate
> Run the applicable acceptance checks for the active task. Report commands, actual results and remaining gaps. Do not mark the task complete unless its criteria are satisfied.

## Implement (optional)
> Implement only the explicitly requested step, including focused tests. Explain the changes and run applicable checks. Do not commit or push.
