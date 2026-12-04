package netinfo

import (
	"net"
	"reflect"
	"testing"
)

func TestFilter(t *testing.T) {
	in := []net.IP{
		net.ParseIP("127.0.0.1"),
		net.ParseIP("8.8.8.8"),
		net.ParseIP("10.0.0.5"),
		net.ParseIP("fe80::1"),
		net.ParseIP("172.16.3.4"),
		net.ParseIP("192.168.1.20"),
	}
	got := filter(in)
	want := []string{"192.168.1.20", "10.0.0.5", "172.16.3.4"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestURL(t *testing.T) {
	if got := URL("192.168.1.2", 8765, "abc"); got != "http://192.168.1.2:8765/?t=abc" {
		t.Fatal(got)
	}
	if got := URL("localhost", 80, ""); got != "http://localhost:80/" {
		t.Fatal(got)
	}
}

func TestLANIPsDoesNotPanic(t *testing.T) {
	for _, ip := range LANIPs() {
		if net.ParseIP(ip).To4() == nil {
			t.Fatalf("not IPv4: %s", ip)
		}
	}
}
