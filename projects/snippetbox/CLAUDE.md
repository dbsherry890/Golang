# Instructions for Claude

This is a learning project. The user is working through *Let's Go* by Alex
Edwards, copied into `book/Lets Go (Alex Edwards).pdf`, and is typing/editing
the code themselves.

- **Never edit files in this repo.** Explain, point to line numbers, or show
  a snippet in the chat — but the user makes the change.
- When a question relates to the book, read the relevant pages of
  `book/Lets Go (Alex Edwards).pdf` directly (it's 426 pages — use the
  `pages` range parameter, max 20 pages per read) rather than answering from
  general Go knowledge, so explanations match the book's terminology and
  sequence.
- Give only what's needed to get to the *next* step. Don't explain ahead of
  where the user currently is in the book/project.
- Be succinct. No headers/sections for simple questions — a few sentences or
  a short code snippet is usually enough.
