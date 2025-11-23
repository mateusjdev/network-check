package internal

import (
	"testing"
)

func TestIsNonLoopbackOrLinkLocal(t *testing.T) {
	testCases := []struct {
		name string
		ip   string
		want bool
	}{
		{
			name: "Valid Public IPv4",
			ip:   "8.8.8.8",
			want: true,
		},
		{
			name: "Valid Public IPv6",
			ip:   "2001:4860:4860::8888",
			want: true,
		},
		{
			name: "Valid Private IPv4 (Class A)",
			ip:   "10.0.0.1",
			want: true,
		},
		{
			name: "Valid Private IPv4 (Class C)",
			ip:   "192.168.1.100",
			want: true,
		},
		{
			name: "Loopback IPv4",
			ip:   "127.0.0.1",
			want: false,
		},
		{
			name: "Loopback IPv6",
			ip:   "::1",
			want: false,
		},
		{
			name: "Link-Local Unicast IPv4",
			ip:   "169.254.10.1",
			want: false,
		},
		{
			name: "Link-Local Unicast IPv6",
			ip:   "fe80::1",
			want: false,
		},
		{
			name: "Link-Local Multicast IPv4",
			ip:   "224.0.0.251", // mDNS
			want: false,
		},
		{
			name: "Link-Local Multicast IPv6",
			ip:   "ff02::fb", // mDNSv6
			want: false,
		},
		{
			name: "Invalid IPv4 Address",
			ip:   "999.999.999.999",
			want: false,
		},
		{
			name: "Invalid IPv6 Address",
			ip:   "2001::4860:4860::8888",
			want: false,
		},
		{
			name: "Not an IP Address",
			ip:   "not-an-ip-address",
			want: false,
		},
		{
			name: "Empty String",
			ip:   "",
			want: false,
		},
	}

	for _, tc := range testCases {
		// t.Run enables running sub-tests, which gives clearer output on failure.
		t.Run(tc.name, func(t *testing.T) {
			got := isNonLoopbackOrLinkLocal(tc.ip)

			if got != tc.want {
				t.Errorf("isNonLoopbackOrLinkLocal(%q) = %v; want %v", tc.ip, got, tc.want)
			}
		})
	}
}
