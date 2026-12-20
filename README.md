# Learning Go

A collection of small, runnable Go lessons, ordered from language fundamentals to web APIs and concurrency. Each numbered directory is a separate Go module with its own example program.

I created and organized this repository throughout my Go learning journey. It brings together the concepts, examples, and projects I explored as I progressed from the basics to building APIs and working with concurrency.

## Requirements

- Go 1.27.4, as specified by the workspace file.
- A terminal with Go available on `PATH`.

The root `go.work` file includes the numbered lesson modules so you can run commands from the repository root.

## Run a lesson

Run a lesson from the repository root by using its directory name:

```sh
go run ./01-hello-world
```

To check a specific lesson:

```sh
go test ./14-loops
```

You can also change to a lesson directory first (`cd` works in PowerShell, Command Prompt, and Unix-like shells):

```sh
cd 14-loops
go run .
```

Some lessons use third-party modules or connect to external services. Go will download required modules when needed; examples that rely on a service, such as MongoDB, also need that service available.

## Lessons

### Go fundamentals

| Directory | Topic |
| --- | --- |
| `01-hello-world` | Hello, world |
| `02-variables-and-data-types` | Variables, constants, and data types |
| `03-user-input` | Reading user input |
| `04-type-conversion` | Type conversion |
| `05-math-and-random-numbers` | Math and random numbers |
| `06-time-and-dates` | Time and dates |
| `07-pointers` | Pointers |
| `08-arrays` | Arrays |
| `09-slices` | Slices |
| `10-maps` | Maps |
| `11-structs` | Structs, composition, and enum-style constants |
| `12-if-else` | Conditional statements |
| `13-switch-case` | Switch statements |
| `14-loops` | Loops and range iteration |
| `15-functions` | Functions, variadic arguments, closures, and generics |
| `16-methods` | Methods and interfaces |
| `17-defer` | Deferred calls |
| `18-file-io` | File input and output |

### Web development

| Directory | Topic |
| --- | --- |
| `19-web-requests` | Making web requests |
| `20-urls` | Parsing and building URLs |
| `21-http-verbs` | HTTP methods and verbs |
| `22-json` | JSON encoding and decoding |
| `23-modules` | Modules and packages |
| `24-building-rest-api` | Building a REST API |
| `25-mongodb-api` | Building an API with MongoDB |

### Concurrency

| Directory | Topic |
| --- | --- |
| `26-goroutines` | Goroutines |
| `27-mutexes-and-waitgroups` | Mutexes and wait groups |
| `28-channels` | Channels |

## Repository layout

- `go.work` lists the lesson modules in the workspace.
- Each numbered directory contains its own `go.mod` and lesson code.
- Run one lesson at a time to focus on its examples and output.
