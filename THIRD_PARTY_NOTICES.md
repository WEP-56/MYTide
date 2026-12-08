# Third-party notices

## mygo-music

MYTide derives its music client implementation from [egoist/mygo-music](https://github.com/egoist/mygo-music).
The inherited sources remain under GNU AGPL version 3; see [LICENSE](LICENSE).
Upstream snapshot: `a717245f18e773f27ffe9ee08b330dd101218515`.
Original authors: egoist and the mygo-music contributors. Existing source notices are retained.

The MyGo 1.0 migration also adapts retained UI, playback scheduling and FFT
changes from upstream commits `3196f5f7b4b514e45f3eeb2f1f5f30f76d2884cb`
and `916e356209a559edd182904cfc16e4ba7e9cf8cf`. These adaptations remain
under GNU AGPL version 3 and preserve MYTide's platform interfaces and features.

MYTide changes include the native interface and artwork, application identity,
Windows file URL handling, responsive playback controls, immersive views,
embedded settings, account navigation and the unified queue. Application updates
from the upstream product are disabled. The plugin compatibility version is kept
separate from MYTide's own version. Plugins may use an independent web sign-in
window; this does not render the main application interface.

The React design supplied by the project owner is a visual reference. The
executable renders Go UI and does not bundle the React project. The icon and
interface design previews in public/ were supplied by the MYTide project owner.

### Persistent artwork cache

The shared artwork disk cache and its regression tests are adapted from
[DebuNeko233/mygo-music-is-back commit f00fb7d6e241c9eb397d130130e93a105330a2fe](https://github.com/DebuNeko233/mygo-music-is-back/commit/f00fb7d6e241c9eb397d130130e93a105330a2fe),
authored by set and shared in upstream mygo-music issue #100. These sources
remain under GNU AGPL version 3. MYTide adapts the settings and lifecycle
integration to its embedded native interface.

### Desktop lyrics and proxy settings

Desktop lyrics, font-name parsing, GBK LRC decoding and related tests are
adapted from wang-aaron's contributions in [qq297329239/mygo-music](https://github.com/qq297329239/mygo-music):
`c4cf01ec4e8dc6bc86dfe30794403a7faeed7d2f`,
`2f1f2d9af7db934cfd590d33f8496bda096f6b2e` and
`2b07da082c29e7134217a0ffbc7e39629e9fb7ac` (upstream issue #178).
MYTide adapts lifecycle, display placement and low-overhead behavior and fixes
TTC absolute table offsets. The fork's release, signing and updater changes
are not included.

The shared proxy-client integration is adapted from Heavysnowjakarta's
[commit 143db35b0be986787b6ea21bf12fa62d9e0d84a0](https://github.com/egoist/mygo-music/commit/143db35b0be986787b6ea21bf12fa62d9e0d84a0)
(issue #158). Windows sign-in proxy handling also draws on chux0519's inline
patch in upstream issue #170. MYTide adds OS-aware resolution, atomic policy
selection, validation, loopback bypass and restart-based settings application.
These adapted sources remain under GNU AGPL version 3.

## MyGo

[MyGo](https://github.com/egoist/mygo) is used at
`v1.0.0-beta.6.0.20261208024955-df2f2314ea6b` (upstream commit
`df2f2314ea6b991fc85db6022cad1ecb99b770cb`) under the MIT license:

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

The Windows Music Island's media layout and interaction defaults were informed
by [Wacisland](https://github.com/GEORGEWWWU/Wacisland), copyright 2026 Ryenryen,
published under MIT. MYTide implements its window, input and rendering behavior
in Go / MyGo; Wacisland is not a runtime dependency.

The direct and transitive dependency versions are recorded in [go.mod](go.mod)
and [go.sum](go.sum). Their original license and copyright notices remain in the
corresponding module sources. Optional speech recognition components are
downloaded separately; their licenses remain those of the respective projects.

Community plugins are distributed separately and retain their own licenses.
