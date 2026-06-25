package classify_test

import (
	"reflect"
	"sort"
	"testing"

	"github.com/oscarala/git-leak-check/internal/classify"
)

func TestClassifyIP(t *testing.T) {
	tests := []struct {
		name string
		addr string
		want classify.IPClassification
	}{
		// Public / routable — leaked
		{name: "public ipv4", addr: "8.8.8.8", want: classify.IPPublic},
		{name: "public ipv4 2", addr: "203.0.113.7", want: classify.IPPublic},
		{name: "public ipv6", addr: "2001:4860:4860::8888", want: classify.IPPublic},

		// Private / reserved — low risk
		{name: "rfc1918 10", addr: "10.0.0.1", want: classify.IPPrivate},
		{name: "rfc1918 192.168", addr: "192.168.1.1", want: classify.IPPrivate},
		{name: "rfc1918 172.16", addr: "172.16.5.4", want: classify.IPPrivate},
		{name: "loopback", addr: "127.0.0.1", want: classify.IPPrivate},
		{name: "loopback ipv6", addr: "::1", want: classify.IPPrivate},
		{name: "link-local", addr: "169.254.1.1", want: classify.IPPrivate},
		{name: "unspecified", addr: "0.0.0.0", want: classify.IPPrivate},

		// Garbage — treated as private (non-leak)
		{name: "invalid", addr: "not-an-ip", want: classify.IPPrivate},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := classify.ClassifyIP(tt.addr); got != tt.want {
				t.Errorf("ClassifyIP(%q) = %q, want %q", tt.addr, got, tt.want)
			}
		})
	}
}

func TestExtractIPs(t *testing.T) {
	tests := []struct {
		name string
		text string
		want []string
	}{
		{
			name: "single ipv4",
			text: "deploy to 203.0.113.10 done",
			want: []string{"203.0.113.10"},
		},
		{
			name: "dedup",
			text: "8.8.8.8 and again 8.8.8.8",
			want: []string{"8.8.8.8"},
		},
		{
			name: "mixed v4 and v6",
			text: "hosts 10.0.0.1 and 2001:db8::1",
			want: []string{"10.0.0.1", "2001:db8::1"},
		},
		{
			name: "rejects invalid octets",
			text: "version 999.999.999.999 bumped",
			want: nil,
		},
		{
			name: "no ip",
			text: "just a normal commit message",
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classify.ExtractIPs(tt.text)
			sort.Strings(got)
			want := append([]string(nil), tt.want...)
			sort.Strings(want)
			if len(got) == 0 && len(want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("ExtractIPs(%q) = %v, want %v", tt.text, got, want)
			}
		})
	}
}
