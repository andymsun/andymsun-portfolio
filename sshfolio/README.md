# the SSH room

Start the [local server](../README.md#try-it-locally), or run the built
binary with `SSH_SERVER_ENABLED=false` in a terminal for a single session.

Each connection owns its page stack, prompt, command history, exercises
and cup. The SSH server stores none of that between connections. A visitor
can bring a cup back with its code. `TERM=dumb`, no PTY, or an SSH command
gets plain text. Inputs resolve against the embedded book.

| Files | Responsibility |
| --- | --- |
| `app/runner.go`, `app/portfolio.go` | Wish, terminal negotiation, text requests and switching to the original terminal |
| `home/book.go`, `search.go`, `shell.go` | Public pages, search, file commands |
| `home/model.go`, `view.go`, `clock.go` | Input, layout and clocks for visible exhibits |
| `home/art.go`, `room.go`, `objects.go` | Pixel drawings and terminal palettes |
| `home/exhibits.go`, `boards.go`, `train.go`, `tapdance.go` | Dinner, drafts, play board, audit, the train and the typing exercise |
| `home/coffee*.go`, `recipe.go`, `pocket.go`, `papers.go` | Hand brew, tasting and portable desk state |

## smoke test

1. Connect at 80 × 24. Press `1`, resize to 32 × 12, then press Esc.
   Open `/contact`. The email should be in the first screenful.
2. Paste `/research` with bracketed paste. It should wait for Enter.
   Press `e` and type `Saturday on court 4 is cancelled.` The intentionally
   shallow checker gives it 2/2. Esc returns to research.
3. Open `/when2eat`. Enter finds a match. Enter again confirms it.
   Press `/`, paste `brew v1-18-5-94-2-54-30-288-6` and press Enter.
   Space takes a sip. Press `w` to wait two minutes and `c` to carry the cup.
4. Use ↓ to scroll if needed. Copy the whole `cup` code, including wrapped
   lines. Press Enter to lift the receipt, then disconnect. Paste the code
   into `/` in a new session. You should still have one sip missing, a
   cooler cup and the same dinner slip.
5. To check the recipe, make a new cup with the `brew` line above.
   Its simulated receipt should read 3:11, 258.4 g and 20.4% extraction.

## compatibility

`/classic` opens the earlier terminal. `/home` returns to the room.
Only `/feedback` asks for a rating. Enter saves the rating and optional
note in `.ssh/feedback.log`. Esc cancels. New entries omit usernames and
addresses. The original `.ssh/owner.pub` check still gates `/inbox`.

The optional HTTP endpoint for older clients is separate. Neither the web
room nor SSH visits it or updates a visitor total.
