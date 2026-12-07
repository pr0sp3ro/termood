# Termood

Daylio, but in your terminal. A mood journal where you rate each day, tag what you did, add a note, and look back over weeks and months to see what lifts or drags your mood. Everything stays in a local SQLite file, with no account and no network access.

![Termood: today's entry, monthly calendar and history](docs/screenshot.png)

- **Today**: pick a mood from 1 (Awful) to 5 (Great), tick activities, set a productivity score or mark a rest day, and write a note.
- **History**: browse past days, search notes and filter by date range, mood or activity.
- **Calendar**: a month at a glance, each day colored by mood.

## Installation

Requires Go 1.24+ and a terminal of at least 40 x 12.

```sh
go install github.com/pr0sp3ro/termood/cmd/termood@latest
termood
```

The binary goes to `$(go env GOPATH)/bin`, so make sure it is on your `PATH`.

## What you can do

- **Log a day in seconds.** `Tab` to Mood and press `4`, tick *Walk* and *Good sleep* with `Space`, then `Ctrl+S`.
- **Catch up on a missed day.** Press `Enter` on the date, or `n` in History, and fill in yesterday.
- **Find what bad days have in common.** In History, press `/` and filter by mood `1` or `2` to see which activities keep showing up.
- **Check how sleep affects you.** Filter History by the *Poor sleep* activity and compare the moods.
- **Find a memory.** Filter by note text, like "ramen" or "trip", optionally within a date range.
- **Write longer notes in your editor.** Press `Ctrl+E` in the note section to open `$EDITOR`.

## Keys

| Key | Action |
| --- | --- |
| `[` / `]` | Previous / next view |
| `Tab` / `Shift+Tab` | Next / previous section |
| `h` `j` `k` `l` / arrows | Move |
| `Space` / `Enter` | Select, or start editing |
| `1`-`5` | Set mood or productivity |
| `Ctrl+S` | Save the entry |
| `Ctrl+E` | Edit the note in `$EDITOR` |
| `Esc` | Stop typing or go back |
| `?` | All shortcuts |
| `q` / `Ctrl+C` | Quit |

In History, `e` edits an entry, `/` opens filters and `c` clears them. In Calendar, `h`/`l` change the month and `t` jumps back to today.

An entry needs a mood to be saved. Nothing is saved until you press `Ctrl+S`, and leaving unsaved changes asks whether to save or discard them. The external editor must stay open until you finish editing, for example `nvim` rather than a GUI editor that returns immediately.

## Customizing activities

On first launch Termood writes a default configuration to `~/.config/termood/config.toml`. Edit it to rename moods or to add, remove and reorder categories and activities, then restart Termood. For example, rename the moods and add a category:

```toml
moods = ["Terrible", "Meh", "Fine", "Good", "Amazing"]

[[categories]]
id = "work"
name = "Work"
items = [
  { id = "office", name = "Office" },
  { id = "remote", name = "Remote" },
  { id = "deep-work", name = "Deep work" },
  { id = "meetings", name = "Too many meetings" },
]
```

IDs link past entries to their activities, so keep them unchanged. Renaming a `name` updates it in old entries too, and removing an item hides it without deleting its history.

## Data

| File | Location |
| --- | --- |
| Configuration | `~/.config/termood/config.toml` |
| Journal | `~/.local/share/termood/termood.db` |

`XDG_CONFIG_HOME` and `XDG_DATA_HOME` change the base directories and must be absolute. The journal is not encrypted. To back it up, close Termood and copy both files.

## Development

```sh
go test ./...
```

## License

[MIT](LICENSE)
