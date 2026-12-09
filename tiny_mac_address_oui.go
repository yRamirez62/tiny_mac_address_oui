// Package tiny_mac_address_oui resolves the organizationally unique identifier
// (OUI) portion of a MAC address against a small in-memory table of IEEE
// assignments.
//
// The table is intentionally small and hard-coded. Shipping a full IEEE OUI
// registry would mean a multi-megabyte data file with no standard-library way
// to embed it while keeping the zero-dependency promise. Instead callers who
// need broader coverage can layer their own table on top by using the exported
// Table type directly.
package tiny_mac_address_oui

import (
	"errors"
	"fmt"
	"strings"
)

// Table maps a 24-bit OUI (the top three octets of a MAC address) to the
// organization that owns it. Keys are stored as lowercase hex strings without
// separators, e.g. "001122".
//
// The value is the registered organization name as it appears in the IEEE
// registry, trimmed of surrounding whitespace.
type Table map[string]string

// ErrInvalidMAC is returned when the input cannot be parsed as a MAC address.
var ErrInvalidMAC = errors.New("tiny_mac_address_oui: invalid MAC address")

// ErrUnknownOUI is returned when the OUI is well formed but has no entry in
// the table.
var ErrUnknownOUI = errors.New("tiny_mac_address_oui: unknown OUI")

// DefaultTable holds a handful of well-known IEEE assignments. It is not a
// complete registry; see the package comment for why.
var DefaultTable = Table{
	"00000c": "Cisco Systems, Inc",
	"000142": "Cisco Systems, Inc",
	"000c29": "VMware, Inc.",
	"005056": "VMware, Inc.",
	"080027": "PCS Systemtechnik GmbH",
	"525400": "QEMU virtual NIC",
	"00163e": "Xensource, Inc.",
	"001c42": "Parallels, Inc.",
	"00155d": "Microsoft Corporation",
	"dc4a3e": "Hewlett Packard",
	"3c5a37": "Samsung Electronics Co.,Ltd",
	"fcfbfb": "Cisco Systems, Inc",
}

// NormalizeMAC strips common separators (':', '-', '.') and lowercases the
// result. It does not validate the length or the hex digits; that is left to
// OUI, which needs to report a single error type for malformed input.
func NormalizeMAC(mac string) string {
	replacer := strings.NewReplacer(":", "", "-", "", ".", "")
	return strings.ToLower(replacer.Replace(mac))
}

// OUI returns the OUI portion of mac as a 6-character lowercase hex string.
// It accepts MAC addresses written with colons, hyphens, dots, or no separator
// at all. Both 12-digit (48-bit) and 16-digit (64-bit EUI-64) forms are
// accepted; only the first three octets are used.
//
// An empty string is treated as invalid rather than as a zero OUI, because a
// zero OUI (00:00:00) is a real, if unusual, assignment and conflating the two
// would hide caller bugs.
func OUI(mac string) (string, error) {
	clean := NormalizeMAC(mac)
	if clean == "" {
		return "", fmt.Errorf("%w: empty input", ErrInvalidMAC)
	}
	for _, r := range clean {
		if !isHex(r) {
			return "", fmt.Errorf("%w: non-hex character %q", ErrInvalidMAC, r)
		}
	}
	if len(clean) != 12 && len(clean) != 16 {
		return "", fmt.Errorf("%w: got %d hex digits, want 12 or 16", ErrInvalidMAC, len(clean))
	}
	return clean[:6], nil
}

// Lookup resolves the OUI of mac against the DefaultTable and returns the
// registered organization name.
//
// It returns ErrInvalidMAC if mac is not a parsable address and ErrUnknownOUI
// if the OUI is not present in the table.
func Lookup(mac string) (string, error) {
	return DefaultTable.Lookup(mac)
}

// Lookup resolves the OUI of mac against t. A nil table behaves like an empty
// table and therefore always returns ErrUnknownOUI for well-formed input.
func (t Table) Lookup(mac string) (string, error) {
	oui, err := OUI(mac)
	if err != nil {
		return "", err
	}
	name, ok := t[oui]
	if !ok {
		return "", fmt.Errorf("%w: %s", ErrUnknownOUI, oui)
	}
	return name, nil
}

// isHex reports whether r is an ASCII hexadecimal digit. Using an explicit
// ASCII check rather than unicode.IsDigit keeps the accepted alphabet stable
// across Go versions and rejects full-width digits that would otherwise slip
// through.
func isHex(r rune) bool {
	return (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
}
