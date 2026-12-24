# Help

A short guide to writing notes in Scribble.

## Notes basics

The first line of a note is its title, with or without `# `. Each note has its own page at `/note/<number>`, and `/title/<title>` opens a note by its title.

## Formatting

Each example shows what you type, then what you get.

```markdown
### A heading
```

### A heading

```markdown
**bold**, _italic_, ~~struck~~ and `code`
```

**bold**, _italic_, ~~struck~~ and `code`

```markdown
- milk
- eggs

1. first
2. second
```

- milk
- eggs

1. first
2. second

```markdown
- [x] done
- [ ] to do
```

- [x] done
- [ ] to do

```markdown
| Fruit | Count |
|-------|------:|
| Apple | 3     |
```

| Fruit | Count |
|-------|------:|
| Apple | 3     |

```markdown
> A quote.
```

> A quote.

## Links

```markdown
[a site](https://example.org), [mail me](mailto:me@example.com) and https://example.com
```

[a site](https://example.org), [mail me](mailto:me@example.com) and https://example.com

Only `http`, `https` and `mailto` links are kept; any other link shows as its text. Bare web addresses become links by themselves.

## Images

```markdown
![A description](https://example.com/picture.png)
```

In the editor, use the Image button, or drop or paste a PNG, JPEG, GIF or WebP file: it is uploaded and the Markdown is put in for you. Only images from `http(s)` addresses and this server's `/images/` are shown.

## Links to notes

```markdown
See [[Shopping]] and [[No such note]].
```

See [[Shopping]] and [[No such note]].

A link opens the note with that title, ignoring case. A link to a note that doesn't exist looks like the second one; opening it starts a new note with that title. Renaming a note renames the links to it too.

## Project tags

```markdown
Ask the team about it. #work
```

Ask the team about it. #work

A tag on any line but the title puts the note in that project. Choose a project above the note list to see only its notes.

## HTML

```markdown
<b>not bold</b>
```

<b>not bold</b>

HTML in a note is shown as text, never run.

## Keyboard shortcuts

Press `?` for keyboard shortcuts (in the app, outside a text field). In the desktop app, choose Help > Keyboard shortcuts.

## Code blocks

Put three backticks on the lines before and after the code, with the language after the first three:

````markdown
```go
fmt.Println("Hello")
```
````

```go
fmt.Println("Hello")
```

A code block with no language, or one Scribble doesn't know, stays plain: the language is never guessed. These are the languages you can use; type the name or one of its aliases after the backticks.
