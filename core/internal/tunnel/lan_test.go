package tunnel

import "testing"

func TestPreferredLAN(t *testing.T) {
	for _, tc := range []struct {
		ips            []string
		outbound, want string
	}{
		{nil, "", "127.0.0.1"},
		{[]string{"169.254.1.1", "203.0.113.1"}, "203.0.113.1", "127.0.0.1"},
		{[]string{"172.22.0.1", "192.168.0.10"}, "192.168.0.10", "192.168.0.10"},
		{[]string{"203.0.113.1", "10.1.2.3"}, "203.0.113.1", "10.1.2.3"},
		{[]string{"10.1.2.3"}, "", "10.1.2.3"},
	} {
		if got := preferredLAN(tc.ips, tc.outbound); got != tc.want {
			t.Errorf("preferredLAN(%v, %q)=%s, want %s", tc.ips, tc.outbound, got, tc.want)
		}
	}
}

func TestMobileLANDoesNotFallbackToCellular(t *testing.T) {
	defer mobileLAN.Store(nil)
	SetMobileLAN("192.168.43.1,192.168.43.1,0.0.0.0,127.0.0.1,203.0.113.3,invalid")
	ips := ListLocalIPv4()
	if len(ips) != 1 || ips[0] != "192.168.43.1" {
		t.Fatal(ips)
	}
	ips[0] = "10.0.0.5"
	if DefaultLANIPv4() != "192.168.43.1" {
		t.Fatal("shared snapshot changed")
	}
	SetMobileLAN("")
	if DefaultLANIPv4() != "127.0.0.1" || len(ListLocalIPv4()) != 0 {
		t.Fatal("mobile data treated as LAN")
	}
}
