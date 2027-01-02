# Let's Play Radio for iPhone and iPad

The app shows the phone pages in [docs/forms](../docs/forms), which come with it and open with no signal. Around them it adds what a web page can't do:

- Email with the PDF attached and the address filled in, through Apple's Mail
- Everything typed is kept in the app's own files, not in Safari's storage
- Tabs, PDF preview, and saving to Files

It leaves out the web page's POTA spots and park names, because POTA's server isn't for other programs yet. People type a park's number for their log.

It needs iOS or iPadOS 17. It is not in the App Store yet.

## How it fits together

- `App/native.js` runs before the pages and gives them `window.lprNative`. The pages work the same without it, on the web.
- `App/MainController.swift` does what `native.js` asks. `App/Pages.swift` hands the pages to the web view, `App/Saved.swift` keeps what is typed.
- `copy-pages.sh` copies the pages from `docs` at each build, so there is one copy to change.

## Build and try it

`./try.sh` needs a Mac with Xcode 26 or newer. It uses the app on a simulated iPhone and iPad, and puts pictures in `results`. [The workflow](../.github/workflows/iphone-ipad.yml) does the same for each pull request.

The license has an [additional permission](../LICENSE-APP-STORE.md), because the App Store's terms and the GNU GPL do not fit together without one.
