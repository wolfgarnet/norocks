# Images

Status: approved on 2027-01-01. All four phases are built, and it is still to be tried.

## Goal
One should see what a project's images are, and how they are used, without opening another program: the picture itself,
the frames of a sheet, an animation as it plays. When Claude explains something that is seen on the screen, the project's
own images are shown beside the words.

## Non-goals
- No drawing or editing, and nothing is written in the application's folder.
- No running of the application. What its code moves, lights or mixes isn't in a file, and is told with its frames, a
  flow chart or code.
- No images made by Claude.
- No sound, no video and no 3D models.

## What there is today
- **A file that isn't text is refused** (`codebase.ErrBinary`), on the Code page and in the search.
- **Code that is named** (`part.Spot`) is found by the app in the file, and said to be gone when it is.
- **Figures** beside what is said are charts and pictograms (`figure.go`), and have no images in them.
- **pixframe's `code/browser`** shows a file as text or as what changed in it, and has no place for an image.

## What projects have
Counted in pixelmaster, the first project this is for:
- **234 PNG files.** 108 are at most 64 pixels on their longest side, one is over 2048, and none is over 2 MB. So most must be enlarged to be seen.
- **35 sheets** with a JSON file beside them that says where each frame is: from Aseprite, free-tex-packer and a packer of its
  own. They are in the two forms of the same format, frames as a list or by name. All name an image that is there.
- **23 of them** say how long each frame shows, and 11 name their animations (`frameTags`), as "walk east".
- **55 Aseprite files,** 44 of them with a PNG of the same name beside them.
- **Its own files** say which animation is used when, as `zombie.json` does. These are the project's own format.

## How it works

### One image
```
 assets/spritesheets/zombie.png           432 x 256 · 12 kB

   ┌────────────────────────────────┐
   │                                │
   │       [ the image, x2 ]        │
   │                                │
   └────────────────────────────────┘
 −   x2   +   Fit       Ask about it…
```
- **Opened as any file is:** on the Code page and from the one search.
- **Sharp pixels:** a small image is enlarged by whole numbers and not smoothed. A large one is made smaller to fit.
- **What is see-through** is told by squares behind it, in both themes.

### A sheet and its animations
```
 zombie                                   34 frames

 Animations   [idle east]  idle west  walk east  walk west …

   ┌──────────┐    1     2     3     4
   │ (playing)│   [ ]   [ ]   [ ]   [ ]
   └──────────┘   100   100   100   100 ms

 Pause   ‹   ›   Half speed        The whole sheet
```
- **The app finds the sheet** by the JSON file beside an image, and cuts out the frames itself. Claude isn't asked.
- **Each frame shows as long as the file says,** and the way it is played (forward, backward, back and forth) is the file's too.
- **Without names** all the frames are one animation if they have times, and else single pictures with their names.
- **A file that doesn't hold,** as a frame outside its image, is said to be wrong. The image is shown still.

### In what Claude says
- **Claude names an image,** a frame in it or an animation, and what it shows. The app finds it and shows it beside the words.
- **What isn't there isn't shown in another's place:** it says that it is gone, as with code.
- **Several together** are a row, as each way a zombie walks, or what a tower is before and after.
- **In answers, in explained components and in explained specs,** where code can be named today.
- **"Show it ▼"** has one more way: "With its images". There only when the project has any.

### As an overview
- **A component has its images** among its files: shown small in a row, with their names, and as many more as there are. Pressing one opens it.
- **All the project's images** are a page of their own, by folder, and searched by name.

## Design notes
- **A package without UI,** `picture/`: reads an image's size and its sheet, and gives the frames with their times and names. It is tested with files made in the test.
- **Something to name an image with,** beside `part.Spot`: the file, and a frame or an animation by its name. Kept in the project's file as
  names and never as pixels.
- **Only the application's folder** is read, through the same `os.Root` as code. Files in `agent.Unread` are kept away here too.
- **Limits before an image is opened:** its size is read first, and one over 8192 pixels on a side or 32 MB isn't. Images are read in the background
  and let go of when they are no longer shown.
- **Movement only while it is seen:** an animation stands still when it is out of sight, and `app.still` stops it in tests. A setting stops all of them from starting by themselves.
- **What Claude is told:** the names of images, sheets and animations, which the app has read. It can look at an image itself, as its reading tool takes
  them, but is asked to do so only when what it looks like matters, as that costs more.
- **pixframe:** a view of an image with zoom is something any app could use, so it belongs there. So does a place for it in `code/browser`. Until it has them
  the image is shown in norocks, over the window.

## Phases
- [x] **Phase 1: One image.** Opened on the Code page and from the search, enlarged, with its size. PNG, JPEG and GIF, of a GIF the first frame.
- [x] **Phase 2: Sheets and animations.** The frames of a sheet, its animations by name, played, paused and stepped through. GIFs played too.
- [x] **Phase 3: In what Claude says.** Images, frames and animations beside answers and explanations, and "With its images".
- [x] **Phase 4: As an overview.** The images of a component, and a page with all of the project's.
- [ ] **Tried** on pixelmaster and on one project without sheets.

### Phase 1, as built
In `picture/` and `imageview.go`.
- **On the Code page** the image takes the place of the code, and not a window of its own. Opening a file from the search, from a component or from
  what Claude looked at leads there too.
- **Sizes:** by itself as large as there is room for, at most 16 times, by whole numbers. Smaller and larger by buttons and the wheel, up to 48 times,
  and it is dragged. With the wheel what is under the mouse stays there. Ctrl and the wheel still size the page.
- **Asking about it:** "Ask…" names the file, and Claude reads it itself. The questions for code aren't offered, and an image can't yet
  go along with what is written on Start.
- **Not opened:** over 8192 pixels on a side, over 32 million pixels in all, as they take 128 MB, or a file over 32 MB.
- **A photo turned by its camera** is shown as it is stored, maybe on its side.
- **What a build changed** still says of an image that it isn't text.

### Phase 2, as built
In `picture/sheet.go`, `picture/gif.go` and `playing.go`.
- **The sheet** is the JSON file with the image's own name beside it, as all 35 of pixelmaster's are. One that names another image, or has no frames,
  is left alone. One that doesn't fit its image is said to be wrong, and the image is shown.
- **Opened at the first animation that moves,** which plays by itself unless the user wants nothing to move. A sheet of still pictures opens whole.
- **Under the animation** are its frames: pressing one stops there. Of more than there is room for, those around the one on show.
- **In the whole image** the frame under the mouse is outlined and named, and pressing it shows the animation it is in.
- **Many animations:** up to 8 have a button, and more are in a menu.
- **Layers:** five of pixelmaster's sheets keep each part of a body in frames of its own. They are drawn over each other, and each can be left out. Told
  by the names of the frames, as Aseprite names the layers also where it has put them together. Where a sheet has parts that are never seen at once,
  as two heads, both are there until one is left out.
- **GIFs** play as browsers play them, of up to 32 million pixels for all the frames together. Above that only the first is shown.
- **Not read:** frames lying on their side, and how many times an animation is to repeat: it goes round.

### Phase 3, as built
In `showing.go`, and in `part.Spot`, `prompt/spots.go`.
- **An image is a place,** as lines of code are, with the name of the animation or frame in it. So Claude can name one wherever it names code: in
  answers, conversations, ideas, cards and steps, in components and in explained specs. It isn't asked for images in the review of a build.
- **Found by the app:** the file, and the name in its sheet. When either isn't there it says so, with what was said of it.
- **One image** has the width of the words, and several are in a row. An animation plays while the mouse is over it, and stands at its first frame
  otherwise. Pressing its name opens it on the Code page, at that animation or frame.
- **"With its images"** is under "Show it ▼" for components and explained cards, and for sections and cards where "In the code" is. Only then
  is Claude given the names of the project's images, at most 600. Otherwise it finds them itself, as it does code: naming them each time would cost
  something in every question, also in those that aren't about images.
- **An image is no proof** of what a spec says, nor of one component using another: those need code.
- **Kept in memory:** up to 48 million pixels of those not on show. The project's file has their names only, and is version 46.

### Phase 4, as built
In `gallery.go`.
- **"Its images"** is a page over the window, opened under More, on the Code page before a file is picked, and from a component. Only when
  the project has images. Each folder has its images in rows, the first 24 until the rest are asked for.
- **Searched** by the name of an image, its folder or an animation. An animation that is found is the one shown, and opened.
- **An animation** plays while the mouse is over it, as beside what Claude says. A sheet shows its first animation that moves.
- **Going back:** pressing an image opens it on the Code page. The page with all of them is then as it was left when it is opened again.
- **A component** has its images over its code: the first 6, and up to 200 when asked for. They go by the files it has, without Claude.
- **What can't be shown** is there too and says why, as an Aseprite file with no image exported from it.
- **Looked at in the background,** at most 2000, four at a time, and only those that changed when it is opened again.
- **Large images** are kept small there, at most 400 pixels on a side, except for sheets.

## Settled
1. **The project's own files,** as `zombie.json` with its "walking" and "melee", aren't read by the app. Claude reads them and names the
   animation that is used, so it works for any project.
2. **Playing by itself:** the animation that is opened does, and one in an explanation only while the mouse is over it, so that the page is calm.
3. **`.aseprite` files** aren't read for now. 11 of pixelmaster's 55 have no PNG of the same name; those are named, and said not to be shown.
4. **What a build changed,** before and after as images, is a phase of its own later, when these four are tried.
5. **The view of an image** is made in norocks first, and moved to pixframe once it is known what it needs.

## Revision history
- 2027-01-01: first draft., approved with what it proposed.
- 2027-01-01: phase 1 built.
- 2027-01-01: phase 2 built.
- 2027-01-01: phase 3 built.
- 2027-01-02: phase 4 built.
