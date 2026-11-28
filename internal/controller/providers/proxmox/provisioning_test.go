package proxmox

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
)

func TestPlacementSelectedNodeInventory(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(map[bool]string{false: "inventory", true: "unavailable"}[fail], func(t *testing.T) {
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					t.Fatalf("mutation: %s", r.Method)
				}
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case "/api2/json/nodes/pve1/qemu":
					w.Write([]byte(`{"data":[{"vmid":100,"name":"unclassified-template","template":1},{"vmid":101,"name":"ordinary","template":0}]}`))
				case "/api2/json/nodes/pve1/qemu/100/config":
					w.Write([]byte(`{"data":{"scsi0":"local:base-100-disk-0,size=8G","ide2":"local:cloudinit,media=cdrom","unused0":"local:unused","scsiX":"invalid"}}`))
				case "/api2/json/nodes/pve1/storage":
					w.Write([]byte(`{"data":[{"storage":"images","type":"dir","active":1,"content":"images,snippets","total":1000,"avail":600},{"storage":"offline","active":0,"content":"images"},{"storage":"iso-only","active":1,"content":"iso"}]}`))
				case "/api2/json/nodes/pve1/network":
					if fail {
						http.Error(w, "SECRET PROVIDER ERROR", 500)
						return
					}
					if r.URL.Query().Get("type") != "bridge" {
						t.Error("missing bridge filter")
					}
					w.Write([]byte(`{"data":[{"iface":"vmbr7","active":1,"address":"10.2.3.4"}]}`))
				default:
					t.Errorf("unselected inventory request: %s", r.URL)
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			p := mustNewMultiProvider(t, map[string]*Config{"selected": {Endpoint: server.URL, CAFile: fixtureCA(t, server)}, "other": {Endpoint: "https://unselected.invalid"}}, "other")
			result, err := p.Placement(context.Background(), "selected", "pve1")
			if fail {
				if result != nil || err == nil || strings.Contains(err.Error(), "SECRET") {
					t.Fatalf("unsafe unavailable result: %#v %v", result, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if result.Context != "selected" || len(result.Templates) != 1 || len(result.Templates[0].Disks) != 1 || result.Templates[0].Disks[0].Size != "8G" || len(result.Storages) != 1 || result.Storages[0].Available != 600 || len(result.Bridges) != 1 || result.Bridges[0].Name != "vmbr7" || !result.Diagnostics[0].Configured {
				t.Fatalf("incorrect inventory: %#v", result)
			}
			if len(result.Diagnostics) != 4 || !result.Diagnostics[0].Blocking || !result.Diagnostics[1].Blocking || result.Diagnostics[2].Blocking || result.Diagnostics[3].Blocking {
				t.Fatal("OpenSSH default-path diagnostics must remain informational")
			}
		})
	}
}

func TestPlacementNodeChoicesOnly(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api2/json/nodes" {
			t.Errorf("node-empty queried inventory: %s", r.URL)
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(`{"data":[{"node":"offline","status":"offline"},{"node":"online","status":"online","maxcpu":4,"maxmem":1000,"mem":400}]}`))
	}))
	defer server.Close()
	p := mustNewProvider(t, &Config{Endpoint: server.URL, CAFile: fixtureCA(t, server)})
	result, err := p.Placement(context.Background(), "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Nodes) != 1 || result.Nodes[0].Name != "online" || result.Nodes[0].FreeMemory != 600 || len(result.Templates) != 0 {
		t.Fatalf("incorrect nodes: %#v", result)
	}
}

func TestInspectGuestSSHReturnsFencedBinding(t *testing.T) {
	fixture := &sshHostActionFixture{}
	server := sshActionServer(t, fixture)
	defer server.Close()
	p := boundSafetyProvider(t, server)
	trust, err := p.InspectGuestSSH(context.Background(), "existing")
	if err != nil {
		t.Fatal(err)
	}
	if trust.VMIdentity != "proxmox:pve1:101:"+testVMUUID || trust.IP != "10.0.0.8" || trust.KeyFingerprint != ssh.FingerprintSHA256(sshActionPublicKey(t)) || trust.KnownHosts != "10.0.0.8 "+string(ssh.MarshalAuthorizedKey(sshActionPublicKey(t))) || fixture.submissions.Load() != 1 || fixture.networks.Load() != 2 {
		t.Fatalf("incorrect fenced trust: %#v", trust)
	}
}
