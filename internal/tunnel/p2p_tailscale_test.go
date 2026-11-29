package tunnel

import (
	"net/netip"
	"testing"

	"tailscale.com/ipn/ipnstate"
)

func TestTailnetURL(t *testing.T) {
	tests := []struct {
		name    string
		status  *ipnstate.Status
		want    string
		wantErr bool
	}{
		{
			name:   "magicdns fqdn",
			status: &ipnstate.Status{Self: &ipnstate.PeerStatus{DNSName: "flashport-3000-abc.tailnet.ts.net."}},
			want:   "http://flashport-3000-abc.tailnet.ts.net",
		},
		{
			name:   "falls back to tailnet ip",
			status: &ipnstate.Status{Self: &ipnstate.PeerStatus{TailscaleIPs: []netip.Addr{netip.MustParseAddr("100.101.102.103")}}},
			want:   "http://100.101.102.103",
		},
		{
			name:    "nil status",
			status:  nil,
			wantErr: true,
		},
		{
			name:    "missing self",
			status:  &ipnstate.Status{},
			wantErr: true,
		},
		{
			name:    "no dns name or ip",
			status:  &ipnstate.Status{Self: &ipnstate.PeerStatus{}},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tailnetURL(tt.status)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
