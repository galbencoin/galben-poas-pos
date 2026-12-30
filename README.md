# galben-poas-pos

Defines the stake requirements used by Galben consensus.

This repository is an internal Go module of the Galben node (`galben.org/node/internal/poas/pos`).

## Features

- Required stake calculation by block height
- Stake release height calculation

## Rules

Stake is mandatory from height 11. The required total is half the base subsidy of the candidate height, before the adjustment for fee history, rounded down to minimum units. Fees do not change it.

| Height | Required stake |
| --- | ---: |
| 1 to 10 | 0 GLB |
| From 11 | 5 GLB |
| From 105,120 | 4.5 GLB |
| From 2,312,640 | 0.5 GLB |

The table shows only the first reduction and the permanent minimum. The base subsidy falls by 10% every 105,120 blocks in between.

A deposit included at height H can be reused from height H + 1.

## Functions

| Function | Purpose |
| --- | --- |
| `RequiredStake(height)` | Minimum stake with the compiled activation height |
| `RequiredStakeFrom(height, activation)` | Minimum stake with an explicit activation height |
| `ReleaseHeight(height)` | First height at which a deposit can be reused |
| `ReleaseAfter(height, lock)` | Release height with an explicit lock duration |

The variants with explicit values support experimental testnet rules. `ReleaseAfter` rejects height zero, a zero lock and results that exceed uint64.

This module only calculates amounts and heights. `galben-state` checks the deposits, their single source address and their funding.

## Flow

```text
building a block:  RequiredStakeFrom(height, activation) -> amount to deposit
checking a block:  sum of deposits >= RequiredStakeFrom(height, activation)
closing a block:   ReleaseAfter(height, lock) -> height at which the funds return
```

## Ports and adapters

The module has no interfaces and keeps no state. It imports only `galben-monetary`, for the base subsidy.

| Consumer | Uses |
| --- | --- |
| `galben-mining` | `RequiredStakeFrom`, to choose the deposits of a new block |
| `galben-state` | `RequiredStakeFrom` and `ReleaseAfter`, to check and lock the deposits |
| `galben-block` | Default activation height and lock for `DefaultRules` |

## Example

Save this as `example_test.go` in this directory and run `go test -run Example`.

```go
package pos_test

import (
	"fmt"

	"galben.org/node/internal/poas/pos"
)

func Example() {
	for _, height := range []uint64{10, 11, 105_120} {
		stake, err := pos.RequiredStake(height)
		if err != nil {
			panic(err)
		}
		release, _ := pos.ReleaseHeight(height)
		fmt.Println(height, stake, release)
	}
	// Output:
	// 10 0.00000000 11
	// 11 5.00000000 12
	// 105120 4.50000000 105121
}
```

## Requirements

- Go 1.27.4 or later, as specified in `go.mod`.
- The `galben-monetary` module version pinned in `go.mod`, from the module cache or a configured proxy, or its sibling checkout in a local Go workspace.

## Build

This is a library, so `go build` only checks that it compiles:

```sh
go build ./...
```

## Testing

Run from this repository directory:

```sh
go test ./...
```

## License

Released into the public domain under the Unlicense. See [LICENSE](LICENSE) for details.
