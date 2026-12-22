# loft

A sample project, made to show [treefy](https://github.com/Ouzx/treefy): its code, its history and its pull requests were written for the demos.

loft keeps the pigeons of [homing](https://github.com/Ouzx/homing). Give it a letter, and a free pigeon carries it from one city to another, as fast as a pigeon flies. Nobody reads the letter before the pigeon lands.

It is RFC 1149 with better manners: one letter a pigeon, and no dropped packets so far.

## Run it

You need Go 1.27.

```sh
go run .
```

| Setting | What | Default |
| --- | --- | --- |
| `LOFT_ADDR` | where it listens | `:8149` |
| `LOFT_DB` | its SQLite file | `loft.db` |
| `LOFT_SPEED` | how many times faster than life time runs | `1` |

Paris to London takes a pigeon four or five hours. `LOFT_SPEED=3600 go run .` makes it seconds.

## Work on it

`make lint test build` is what CI runs. After you change a query or a migration, `make generate` writes sqlc's code again.

The flows are drawn in [docs/index.md](docs/index.md).
