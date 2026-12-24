**Downloading no longer fills the memory**

### Fixed
- The server could run out of memory and stop answering while downloading several albums. Each search or download cut short left some 85 MB in `/tmp`, which often lives in memory. Temporary files now go under the data directory and are removed however the download ends.

### Updating
Pause the queue in Downloads, update, and resume it. The restart of the update empties what was left in `/tmp`.
