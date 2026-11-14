# modelname

[![Go Reference](https://pkg.go.dev/badge/github.com/BoNour/modelname.svg)](https://pkg.go.dev/github.com/BoNour/modelname)

Parse AI model names into something you can sort.

```go
m := modelname.Parse("claude-opus-4-1-20250805")

m.Vendor  // "anthropic"
m.Family  // "claude-opus"
m.Version // "4.1"
m.Date    // 2025-08-05
```

I kept writing the same regex every time a new model came out, and it broke
every time a lab changed how they name things. So this is that regex, plus
the fixes.

It reads API IDs (`gpt-4.1-mini`, `meta-llama/llama-3.3-70b-instruct:free`)
and display names (`Gemini 3.1 Pro Preview`) the same way. Old and new
Claude names land in the same family, so `claude-3-5-sonnet` and
`claude-sonnet-4-5` can be compared.

## Install

```
go get github.com/BoNour/modelname
```

## Command line

```
go install github.com/BoNour/modelname/cmd/modelname@latest
```

Or `sudo snap install modelname`, `choco install modelname`, or grab a
binary from the releases page.

```
$ modelname claude-opus-4-1-20250805 "Gemini 3.1 Pro Preview"
claude-opus-4-1-20250805  anthropic  claude-opus  4.1  date 2025-08-05
Gemini 3.1 Pro Preview    google     gemini-pro   3.1  preview
```

No arguments reads one ID per line from stdin. `-json` prints JSON lines,
`-latest claude-sonnet` prints the newest ID in that family.

## Newest in a family

```go
ids := []string{"claude-sonnet-4-5", "claude-3-7-sonnet-20250219", "claude-sonnet-4-6"}
id, _ := modelname.Latest(ids, "claude-sonnet") // "claude-sonnet-4-6"
```

`Compare(a, b)` gives you the ordering if you want to sort a whole list.

## What it won't do

It doesn't know about every model and it doesn't call any API. It's string
parsing. If a name is weird enough it'll put everything in `Family` and leave
`Version` empty, which is usually the right call.

Most of the test cases are real names from [whizi.io/models](https://whizi.io/models/).
If you find one it gets wrong, open an issue with the name.

## License

MIT
