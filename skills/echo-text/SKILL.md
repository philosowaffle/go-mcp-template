---
name: echo-text
description: Repeat text back to the user with the echo tool. An example skill showing the shape of a skill; replace it.
---

# Echo text

Use this when the user asks to have text repeated back exactly.

1. Take the text the user wants repeated, unchanged.
2. Call `echo` with it as `text`. Empty text is an error, so ask for the text first
   if there is none.
3. Reply with the `text` field of the result.

`reference/notes.md` shows a supporting file: a skill can carry references, examples
or templates next to SKILL.md, and the client reads them only when it needs them.
