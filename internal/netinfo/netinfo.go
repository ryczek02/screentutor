// Package netinfo finds the addresses other devices on the LAN can use.
package netinfo

import (
	"net"
	"sort"
	"strconv"
)

// LANIPs returns private IPv4 addresses of the machine's active interfaces.
func LANIPs() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var out []string
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok {
				out = append(out, filter([]net.IP{n.IP})...)
			}
		}
	}
	return out
}

// filter keeps private IPv4 addresses, sorted with 192.168.x.x first
// because that is the usual home router range.
func filter(ips []net.IP) []string {
	var out []string
	for _, ip := range ips {
		v4 := ip.To4()
		if v4 == nil || !v4.IsPrivate() {
			continue
		}
		out = append(out, v4.String())
	}
	sort.SliceStable(out, func(i, j int) bool { return rank(out[i]) < rank(out[j]) })
	return out
}

func rank(ip string) int {
	switch {
	case len(ip) >= 8 && ip[:8] == "192.168.":
		return 0
	case len(ip) >= 3 && ip[:3] == "10.":
		return 1
	default:
		return 2
	}
}

// URL builds the page address for host, port and token.
func URL(host string, port int, token string) string {
	u := "http://" + net.JoinHostPort(host, strconv.Itoa(port)) + "/"
	if token != "" {
		u += "?t=" + token
	}
	return u
}
