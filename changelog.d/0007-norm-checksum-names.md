[BugFixes]
- The `.sha1` and `.sha256` files name the plugin file without the
  `releases/` folder, so `shasum -c` works on downloaded files.
