# andy@home

i work on the play board for uchicago badminton. i also stand there waiting
to play. a screen can have my name on it and still leave me wondering which
court to walk to.

this is my portfolio. you can get to the same desk in a browser or over SSH.

## what time was dinner again?

this cup’s been sitting here since december 12, 2026. two sips missing.
[open the room locally](#try-it-locally), press `/`, paste this line and hit Enter.

```text
cup c1.v1-18-5-94-2-54-30-288-6.tpyfe8.h.0.6o.bl
```

press `m` to move the mug. lift the receipt. already had a cup here?
press `u` on that screen to get yours back, dinner slip and all.

## try it locally

Open `index.html`. The site is static. Choose **plain text** for a single
reading order, or turn off JavaScript. **Résumé** prints on one page.
The [original editor](editor.html) still has the Series 1 and Opus 2
espresso simulator.

From the repository root, run the SSH app in its own temporary directory.
It creates a local host key there. Use Go 1.22.5 or later.

```sh
demo=$(mktemp -d "$PWD/.home-local-XXXXXX")
go -C sshfolio build -mod=readonly -p 1 -o "$demo/room" .
(cd "$demo" && HOST=127.0.0.1 PORT=48600 HTTP_ADDR= SSH_SERVER_ENABLED=true ./room)
```

In another terminal, run these commands. The first opens the room.
Ctrl+D leaves it. The second prints the résumé. Try `contact`, `projects`
or `plain` in place of `resume`.

```sh
ssh -p 48600 localhost
ssh -T -p 48600 localhost resume
```

Ctrl+C in the server terminal stops the local server. Reuse the same demo
directory to keep the host key between runs.

## a few things i’d try

- Paste [the Lawvics project URL](https://github.com/andymsun/lawvics) into
  `/`. Try Illinois. Follow the link to the two checks and see if you can
  get a perfect score with a wrong answer.
- In **Projects**, press `t` or click “maybe i am that one user.”
  Try correcting a typo, then practice the word you had to fix.
- In **SAMOA**, pick a day when the drafts disagree. Check who moved to
  court 4. Finish two games, undo them and reverse the order.
- Confirm dinner in **when2eat**. Make coffee. Back at the desk, move the
  mug or press `m`. The browser remembers the sample slip and cup locally.
- A `brew` code makes a fresh cup. A `cup` code carries a snapshot, including
  the brew clock, sips and dinner slip. Paste either into `/` on either
  client. Copies cool independently. No account or cross-device sync.
  Undo restores the previous desk once per pickup or clear, within that session.

Use arrows and Enter, digits, or `/` to jump. Esc goes back. Press `t` at
the web desk or `:` in SSH for the portfolio terminal. Try `ls projects`,
`cat about.md`, `grep badminton` or `open train`. These commands read the
public pages. They can’t run programs on the host.

## edit and check

The copy lives in `sshfolio/home/book.json`. Shared examples live in
`sshfolio/home/samples.json`. Go embeds both. Rebuild the static HTML after
editing them or `web/build.mjs`.

```sh
node web/build.mjs
node web/build.mjs --check
go -C sshfolio test -p 1 ./...
go -C sshfolio vet -p 1 ./...
```

After changing terminal art, refresh its web images as well.

```sh
go -C sshfolio run ./cmd/desk > web/desk.png
go -C sshfolio run ./cmd/desk -objects > web/objects.png
```

[SSH notes](sshfolio/README.md) cover the session model and a smoke test.
[Earlier design notes](docs/direction.md) describe the original editor.
