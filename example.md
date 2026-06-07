# mdv — Markdown viewer demo

This page exercises everything `mdv` renders. **Bold**, *italic*, ~~strikethrough~~, and `inline code` all work, as do [links](https://example.com).

## Code blocks

```typescript
interface Doc {
  title: string;
  tags?: string[];
}

export function greet(doc: Doc): string {
  // Highlighted with highlight.js
  return `Hello, ${doc.title}!`;
}
```

```bash
mdv notes.md          # open in browser
mdv notes.md --port 8080
```

## Blockquote

> Simplicity is the ultimate sophistication.
> — every design book ever

## Table

| Feature        | Status | Notes                     |
| -------------- | :----: | ------------------------- |
| GFM rendering  |   ✅   | via marked                |
| Syntax colors  |   ✅   | highlight.js              |
| Live reload    |   ✅   | save the file, watch this |
| Dark mode      |   ✅   | follows your OS setting   |

## Lists

1. Ordered item
2. Another one
   - Nested bullet
   - With `code`

- [x] Task done
- [ ] Task pending

## Horizontal rule

---

That's it. Edit this file and save — the page updates instantly.
