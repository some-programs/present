# Refactoring plan: page rendering out of package main and pkg/present

Each step is one commit that builds, passes `go test ./...` and
`go run . lint -r examples`, and does one thing.

The order follows two rules:

- Independent cleanups come first, so the large moves only move code.
- No commit lets the code around a `.play` snippet reach a page that
  cannot run it. Step 4 made the template write it only for playable
  code, so removing `present.PlayEnabled` (step 8) is safe.

## Done

1. `56082b6` Lint: `play-language` ignores space before `#!`, as
   `socket.shebang` does.
2. `2e51da3` Remove `Code.Raw`. API break.
3. `7f69b4f` `present.DiagramType`, with `DiagramTypeOf`, `DiagramTypes` and
   `IsDiagram`: one table of diagram extensions, in pkg/present.
   `diagramTools` in main is keyed by type, and `TestDiagramTools` checks
   that every type has a tool. `source.go` uses `present.IsDiagram`.
4. `773f043` `Code.Prefix` and `Code.Suffix`, set for every `.play`;
   `Code.Play` means "a .play command". `Code.Text` is only the visible
   `<pre>`, and the `"code"` template writes the hidden ones `if playable .`.
   API break: templates outside the repo must write `.Prefix` and `.Suffix`.

## Checking that pages do not change

Steps 5 to 10 change no page. Check each against the commit before it:

- Build the old tree: `git archive HEAD | tar -x -C /tmp/base/src`, then
  `go build` there.
- In `examples/`, serve the old and the new binary on two ports with the
  same flags, fetch `code.slide`, `intro.slide`, `media.slide` and
  `notes.article`, and `cmp` them. Flags: none, `-play=false`, `-notes`
  (also fetch `code.slide?notes`), `-no-preload`, `-thankyou`, `-hot`,
  `-doc` (fetch `/_examples/intro.slide`).
- Export the same files with both binaries, with and without `-source`,
  and `diff -r` the output.

Static files are served at content-hashed names, so a commit that edits a
file in `static/` changes the pages that link to it. Keep such edits out of
these steps (see step 11).

## 5. `isDoc` by extension

- `dir.go`: `isDoc` goes by a table of the extensions `.slide` and
  `.article`, not by `contentTemplate`, so it works before the templates
  are parsed.
- `hot_test.go`: `TestHotHandler` no longer calls `initTemplates`.

Main only.

## 6. Rename the `page` variables in export.go

`page` → `pageFile` in `exportDocs` and `exportDoc`, and the `pages` map as
fits, so that step 10 can import package `page`. Main only, no change in
behavior.

## 7. `ThankYou` and `Hot` as page data

- `dir.go`: `pageData` has `ThankYou` and `Hot`, set in `newPageData`; the
  `thankYou` and `hot` template functions go.
- `templates/slides.tmpl` and `article.tmpl`: `.ThankYou` and `.Hot`
  (`$.` inside a `range`).
- Export gets `-thankyou` from the serve flags (`exportSharedFlags`), and
  never `-hot`.

Main only.

## 8. Take the switches out of pkg/present

- `pkg/present/code.go`: remove `PlayEnabled`, `NotesEnabled`,
  `PreloadEnabled` and the TODO about them.
- `pkg/present/present.go`: `Doc.Render` passes only the doc and the
  template. Remove `Section.Render`, which nothing calls.
- `main.go`: `play` and `notes` become flag variables of main;
  `-no-preload` stays as it is.
- `dir.go`: `pageData` has `Play`, `Notes` and `Preload` instead of
  `PlayEnabled`, `NotesEnabled` and `PreloadEnabled`; the templates use
  them.
- `playable` closes over the play setting that `initTemplates` is given,
  since element templates do not see the page data. `initPlayground`, the
  localhost warning and the `?notes` check in `dirHandler` use main's
  variables.
- Export passes its own settings: no play, no notes, preload. `-play` is
  not one of `exportSharedFlags`; keep it that way.
- `export_test.go`: `runExport` no longer saves and restores globals.

API break: the three variables and `Section.Render` are gone.

## 9. Move the source panel to `internal/page`

- `source.go` → `internal/page/source.go`, with `SlideSource`,
  `SourceFile`, `SourceLine` and `SlideSources` exported.
  `sourceFileName` stays in main (it knows the content roots).
- The `SlideSources`, `commandFiles` and `TestSourceBlocks` tests move to
  `internal/page/source_test.go`, reading the examples with
  `os.DirFS("../../examples")` (embed cannot reach outside the package).
  `TestSourceFileName` and `TestRenderDocSource` stay in main.

Only a move: no change in behavior.

## 10. Add `page.Renderer`

- `internal/page/page.go`: `New(Config)` returns a `Renderer`. `Config`
  has `Play`, `Notes`, `Preload`, `ThankYou`, `Hot`, `InlineFonts` and
  `StaticURL` (nil keeps paths as they are); its zero value gives a page
  none of its optional parts. A struct, not options: the package is
  internal and has two callers.
- `Page(w, doc, docFile, sources)` renders a slide presentation or an
  article, by the extension of `docFile`. Callers decide whether there are
  sources (only slides have them; articles do not show them).
- `Notes(w, doc)` renders the presenter notes window; `sectionNotes` moves
  with it. The notes template is in `slides.tmpl`, so it moves here too.
- `templates/{action,article,slides}.tmpl` → `internal/page/templates/`,
  embedded by the package. `templates/dir.tmpl` and `doc.tmpl` stay.
- `dir.go`: the renderer is built in `initPages` (renamed from
  `initTemplates`); `pageData`, `newPageData`, `renderNotes`,
  `sectionNotes` and `playable` go. `export.go`: the exporter has its own
  renderer.
- `notes_test.go` → `internal/page/notes_test.go`; `TestPagePlay` in
  `internal/page/page_test.go`.

## 11. Update the template paths in comments

`static/fonts/README.md`, `ts/notes.ts` and `ts/globals.d.ts` name
`templates/slides.tmpl`; point them to `internal/page/templates/`, then
`npm run build` for `static/js/notes.js`. This changes the hashed name of
`notes.js`, and so every slide page, which is why it is not in step 10.

## Later, each on its own

- Move `action.tmpl` into pkg/present so that `present.Template()` comes
  with element templates, `playable` defaulting to `c.Play` and the
  renderer replacing it. The `.play` HTML rule then lives in one package.
  Decide then whether `Doc.Render` stays.
- Replace `present.Context` with a `Parser` made by `New(opts...)`, with
  `WithReadFile` and `WithFS` (which does the `filepath.ToSlash` that
  `examples.go` and `hot.go` do). API break. Keep the `ctx` parameter
  names of the `parse*` functions to keep the diff small.
- `present.Lint` still uses `os.Stat` and `os.ReadFile`; let it read
  through a `Context` (or `Parser`) or an `fs.FS`.
- `hotFiles` repeats the `ToSlash` of `parse` to record what it reads; a
  recording `fs.FS` would do.
- A `server` struct in main for the renderer, `dirListTemplate` and the
  flag values, as `exporter` does for export.
- `doc.go` has a blank line before `*/` that gofmt removes.
