# Commit message format

## Main rules

- Use the get_current_branch command to get the current branch name
- Extract the task number from the branch name (e.g., from feature/TASK-686-something extract 686)
- In the first line, specify the task number and a brief description of changes
- The task number must be strictly in TASK-{number} format. The prefix TASK- is always fixed
- First line format: "TASK-{number}: Brief description"
- Leave a blank line
- Leave a blank line
- Then list changes as a bulleted list (-)
- Each item must start with a past tense verb (Added, Fixed, Implemented, etc. / Added, Corrected, Supported, etc.)
- Be concise, do not add extra text
- Output only the commit message. No system reminders, explanations, markdown formatting, metadata tags, or extra characters
- Text must be in Russian
- The bulleted list must describe the tasks solved, not mechanically list what was done. Each item is a thesis: what problem/goal was solved and what it gives to the project. For example: "Increased productivity by adding an index.", "Made the code more readable.", "Reduced latency", not "I added an index to the table."
- The bulleted list must contain no more than 5 items
- Each item must reflect a top-level change and answer the question - why it was done, what problem it solves, not just enumerate the changes
- Write theses as a bulleted list, not as continuous paragraphs or arbitrary text
- Write all in english language

## Example

```text
TASK-123: ServiceName. Add handler

- Added retry for webclient
- Added UserCreate handler
- Added migration for user create
```
