# ezrank

`ezrank` is a command-line tool for ranking items through pairwise comparisons.

## Run

With Go 1.22 or later installed, run from the repository root:

```sh
go run . -i input.txt -o ranked.txt
```

Put one item per line in `input.txt`. `ezrank` shuffles the items and shows each comparison. Enter `1` when the first item ranks higher than the second or `2` when it ranks lower. Press Enter after each response.

The finished ranking goes into `ranked.txt`, highest item first. Leading and trailing spaces, blank lines, and duplicates are kept. Each output item ends with a newline. The output uses the first line ending from `-i`, then falls back to `-ri` if supplied or LF if neither file contains a newline. If an item ends with a literal carriage return, the output uses CRLF so the item can be read back intact. The destination is replaced only when the ranking is complete, and existing regular files keep their permissions.

To add new items to an existing ranking, provide its path with `-ri`:

```sh
go run . -i new-items.txt -ri ranked.txt -o updated-ranking.txt
```

`ezrank` keeps the relative order of the items from `-ri` and skips any line from `-i` that exactly matches a line in `-ri`, including case and whitespace. Repeated lines from `-i` that are absent from `-ri` are ranked separately. Both `-i` and `-o` are required. If every input item is skipped or `-i` is empty, the existing ranking is written without prompting.

## Build

```sh
go build -o ezrank .
./ezrank --help
```
