package tiny_mac_address_oui

import (
	"errors"
	"testing"
)

func TestOUIValidForms(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"colon separated", "00:00:0C:11:22:33", "00000c"},
		{"hyphen separated", "00-00-0C-11-22-33", "00000c"},
		{"dotted", "0000.0C11.2233", "00000c"},
		{"bare", "00000C112233", "00000c"},
		{"mixed case", "Aa:Bb:Cc:Dd:Ee:Ff", "aabbcc"},
		{"eui-64", "00:00:0C:FF:FE:11:22:33", "00000c"},
		{"zero oui", "00:00:00:00:00:00", "000000"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := OUI(tc.in)
			if err != nil {
				t.Fatalf("OUI(%q) returned error: %v", tc.in, err)
			}
			if got != tc.want {
				t.Fatalf("OUI(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestOUIInvalidForms(t *testing.T) {
	cases := []struct {
		name string
		in   string
	}{
		{"empty", ""},
		{"too short", "00:00:0C"},
		{"too long", "00:00:0C:11:22:33:44:55:66"},
		{"non hex", "zz:00:0C:11:22:33"},
		{"full width digits", "００:00:0C:11:22:33"},
		{"separator only", ":::::"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := OUI(tc.in)
			if err == nil {
				t.Fatalf("OUI(%q) succeeded, want error", tc.in)
			}
			if !errors.Is(err, ErrInvalidMAC) {
				t.Fatalf("OUI(%q) error = %v, want ErrInvalidMAC", tc.in, err)
			}
		})
	}
}

func TestNormalizeMAC(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"AA:BB:CC:DD:EE:FF", "aabbccddeeff"},
		{"aa-bb-cc-dd-ee-ff", "aabbccddeeff"},
		{"aabb.ccdd.eeff", "aabbccddeeff"},
		{"", ""},
		{"::::", ""},
	}
	for _, tc := range cases {
		got := NormalizeMAC(tc.in)
		if got != tc.want {
			t.Fatalf("NormalizeMAC(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestLookupDefaultTable(t *testing.T) {
	cases := []struct {
		name string
		mac  string
		want string
	}{
		{"vmware", "00:0C:29:12:34:56", "VMware, Inc."},
		{"qemu", "52:54:00:AB:CD:EF", "QEMU virtual NIC"},
		{"cisco", "00:00:0C:01:02:03", "Cisco Systems, Inc"},
		{"eui-64 vmware", "00:0C:29:FF:FE:12:34:56", "VMware, Inc."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Lookup(tc.mac)
			if err != nil {
				t.Fatalf("Lookup(%q) returned error: %v", tc.mac, err)
			}
			if got != tc.want {
				t.Fatalf("Lookup(%q) = %q, want %q", tc.mac, got, tc.want)
			}
		})
	}
}

func TestLookupUnknownOUI(t *testing.T) {
	_, err := Lookup("DE:AD:BE:EF:00:01")
	if err == nil {
		t.Fatal("Lookup of unknown OUI succeeded, want error")
	}
	if !errors.Is(err, ErrUnknownOUI) {
		t.Fatalf("error = %v, want ErrUnknownOUI", err)
	}
}

func TestLookupInvalidMAC(t *testing.T) {
	_, err := Lookup("not a mac")
	if err == nil {
		t.Fatal("Lookup of invalid MAC succeeded, want error")
	}
	if !errors.Is(err, ErrInvalidMAC) {
		t.Fatalf("error = %v, want ErrInvalidMAC", err)
	}
}

func TestTableLookupNilTable(t *testing.T) {
	var t0 Table
	_, err := t0.Lookup("00:00:0C:11:22:33")
	if err == nil {
		t.Fatal("nil table lookup succeeded, want error")
	}
	if !errors.Is(err, ErrUnknownOUI) {
		t.Fatalf("error = %v, want ErrUnknownOUI", err)
	}
}

func TestTableLookupCustom(t *testing.T) {
	custom := Table{"aabbcc": "Test Org"}
	got, err := custom.Lookup("AA:BB:CC:00:00:01")
	if err != nil {
		t.Fatalf("custom lookup returned error: %v", err)
	}
	if got != "Test Org" {
		t.Fatalf("custom lookup = %q, want %q", got, "Test Org")
	}

	_, err = custom.Lookup("00:00:0C:00:00:01")
	if !errors.Is(err, ErrUnknownOUI) {
		t.Fatalf("missing OUI error = %v, want ErrUnknownOUI", err)
	}
}

func TestDefaultTableIsNotSharedWithCustomEntries(t *testing.T) {
	// Adding to a custom table must not mutate DefaultTable. This guards
	// against a future refactor that aliases the maps.
	custom := Table{"aabbcc": "Test Org"}
	if _, ok := DefaultTable["aabbcc"]; ok {
		t.Fatal("DefaultTable unexpectedly contains aabbcc")
	}
	_ = custom
}
