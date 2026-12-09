# tiny_mac_address_oui

Resolves the organizationally unique identifier (OUI) portion of a MAC address against a small in-memory table of IEEE assignments.

```go
package main

import (
	"fmt"

	ou "github.com/example/tiny_mac_address_oui"
)

func main() {
	name, err := ou.Lookup("00:0C:29:12:34:56")
	if err != nil {
		fmt.Println("lookup failed:", err)
		return
	}
	fmt.Println(name) // VMware, Inc.
}
```

## Why this exists

The IEEE publishes a registry of OUI assignments, but the full list is a multi-megabyte data file. The Go standard library has no way to embed a file at build time without generating Go source, and pulling in a code-generation step or a third-party embedder would defeat the point of a tiny helper. The trade-off here is coverage: `DefaultTable` contains a dozen common virtualization and hardware vendors, and callers who need more can build their own `Table` from the registry and pass it around. The parsing and lookup code is the part worth sharing; the registry is data.

## API

- `OUI(mac string) (string, error)` returns the 6-character lowercase hex OUI of a MAC address.
- `NormalizeMAC(mac string) string` strips `:`, `-`, and `.` separators and lowercases the result.
- `Lookup(mac string) (string, error)` resolves a MAC address against `DefaultTable`.
- `Table` is a `map[string]string` keyed by 6-character lowercase hex OUI.
- `Table.Lookup(mac string) (string, error)` resolves against a custom table.
- `DefaultTable` is the built-in table.
- `ErrInvalidMAC` and `ErrUnknownOUI` are sentinel errors suitable for `errors.Is`.

## Edge cases

- Both 48-bit MAC addresses and 64-bit EUI-64 identifiers are accepted; only the first three octets are used. Separators may be `:`, `-`, or `.`, or absent entirely, and must be consistent in position but not in kind: `00:00:0C:11:22:33`, `00-00-0C-11-22-33`, `0000.0C11.2233`, and `00000C112233` all resolve to `00000c`.
- An empty string is rejected as `ErrInvalidMAC` rather than treated as the zero OUI `000000`. The zero OUI is a real, if unusual, assignment, and conflating "no input" with "all-zero address" would hide caller bugs.
- A nil `Table` behaves like an empty table and returns `ErrUnknownOUI` for well-formed input.
