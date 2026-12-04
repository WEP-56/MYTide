# Third-party notices

## mygo-music

MYTide derives its music client implementation from [egoist/mygo-music](https://github.com/egoist/mygo-music).
The inherited sources remain under GNU AGPL version 3; see [LICENSE](LICENSE).
Upstream snapshot: `a717245f18e773f27ffe9ee08b330dd101218515`.
Original authors: egoist and the mygo-music contributors. Existing source notices are retained.

MYTide changes include the native interface and artwork, application identity,
Windows file URL handling, responsive playback controls, immersive views,
embedded settings, account navigation and the unified queue. Application updates
from the upstream product are disabled. The plugin compatibility version is kept
separate from MYTide's own version. Plugins may use an independent web sign-in
window; this does not render the main application interface.

The React design supplied by the project owner is a visual reference. The
executable renders Go UI and does not bundle the React project. The icon and
interface design previews in public/ were supplied by the MYTide project owner.

## MyGo

[MyGo](https://github.com/egoist/mygo) is used at v0.9.0 under the MIT license:

```text
MIT License

Copyright (c) 2026 MyGo contributors

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

## Other dependencies

The direct and transitive dependency versions are recorded in [go.mod](go.mod)
and [go.sum](go.sum). Their original license and copyright notices remain in the
corresponding module sources. Optional speech recognition components are
downloaded separately; their licenses remain those of the respective projects.

Community plugins are distributed separately and retain their own licenses.
